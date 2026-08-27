package httpflvcompat

import (
	"bytes"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/gwuhaolin/livego/av"
)

type lockedResponseWriter struct {
	mu     sync.Mutex
	header http.Header
	body   bytes.Buffer
}

func newLockedResponseWriter() *lockedResponseWriter {
	return &lockedResponseWriter{header: make(http.Header)}
}

func (w *lockedResponseWriter) Header() http.Header { return w.header }
func (w *lockedResponseWriter) WriteHeader(int)     {}
func (w *lockedResponseWriter) Write(data []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.body.Write(data)
}
func (w *lockedResponseWriter) bytes() []byte {
	w.mu.Lock()
	defer w.mu.Unlock()
	return append([]byte(nil), w.body.Bytes()...)
}

type testVideoHeader struct {
	sequence bool
	keyFrame bool
}

func (h testVideoHeader) IsKeyFrame() bool       { return h.keyFrame }
func (h testVideoHeader) IsSeq() bool            { return h.sequence }
func (h testVideoHeader) CodecID() uint8         { return av.VIDEO_H264 }
func (h testVideoHeader) CompositionTime() int32 { return 0 }

type testAudioHeader struct{ sequence bool }

func (h testAudioHeader) SoundFormat() uint8 { return av.SOUND_AAC }
func (h testAudioHeader) AACPacketType() uint8 {
	if h.sequence {
		return av.AAC_SEQHDR
	}
	return av.AAC_RAW
}

// TestPacketNormalizerLateJoin 验证运行很久后加入的客户端仍从0开始收到连续媒体时间轴。
func TestPacketNormalizerLateJoin(t *testing.T) {
	normalizer := packetNormalizer{}
	videoSequence := &av.Packet{IsVideo: true, TimeStamp: 0, Header: testVideoHeader{sequence: true}}
	if packets := normalizer.push(videoSequence); packets != nil {
		t.Fatalf("sequence header should wait for first media packet: %#v", packets)
	}
	keyFrame := &av.Packet{IsVideo: true, TimeStamp: 1_328_341, Header: testVideoHeader{keyFrame: true}}
	packets := normalizer.push(keyFrame)
	if len(packets) != 2 {
		t.Fatalf("expected sequence header and key frame, got %d", len(packets))
	}
	if packets[0].TimeStamp != 0 || packets[1].TimeStamp != 0 {
		t.Fatalf("initial packets must share zero base: %d, %d", packets[0].TimeStamp, packets[1].TimeStamp)
	}
	next := normalizer.push(&av.Packet{IsVideo: true, TimeStamp: 1_328_381, Header: testVideoHeader{}})
	if len(next) != 1 || next[0].TimeStamp != 40 {
		t.Fatalf("expected next frame at 40ms, got %#v", next)
	}
}

// TestPacketNormalizerKeepsInitializationOrder 验证metadata、AAC和AVC初始化标签顺序不变。
func TestPacketNormalizerKeepsInitializationOrder(t *testing.T) {
	normalizer := packetNormalizer{}
	metadata := &av.Packet{IsMetadata: true, TimeStamp: 0}
	audioSequence := &av.Packet{IsAudio: true, TimeStamp: 0, Header: testAudioHeader{sequence: true}}
	videoSequence := &av.Packet{IsVideo: true, TimeStamp: 0, Header: testVideoHeader{sequence: true}}
	for _, packet := range []*av.Packet{metadata, audioSequence, videoSequence} {
		if result := normalizer.push(packet); result != nil {
			t.Fatalf("initialization packet should be buffered: %#v", result)
		}
	}
	media := &av.Packet{IsVideo: true, TimeStamp: 8_000, Header: testVideoHeader{keyFrame: true}}
	result := normalizer.push(media)
	if len(result) != 4 || result[0] != metadata || result[1] != audioSequence || result[2] != videoSequence || result[3] != media {
		t.Fatalf("initialization order changed: %#v", result)
	}
	for index, packet := range result {
		if packet.TimeStamp != 0 {
			t.Fatalf("packet %d timestamp = %d, want 0", index, packet.TimeStamp)
		}
	}
}

// TestSubtractTimestampSaturates 验证摄像机时间戳回跳时不会发生uint32下溢。
func TestSubtractTimestampSaturates(t *testing.T) {
	if got := subtractTimestamp(7_999, 8_000); got != 0 {
		t.Fatalf("backward timestamp = %d, want 0", got)
	}
	if got := subtractTimestamp(8_040, 8_000); got != 40 {
		t.Fatalf("forward timestamp = %d, want 40", got)
	}
}

// TestClonePacketDoesNotMutateSharedData 验证每个客户端拥有独立Packet和Data。
func TestClonePacketDoesNotMutateSharedData(t *testing.T) {
	original := &av.Packet{TimeStamp: 100, Data: []byte{1, 2, 3}}
	cloned := clonePacket(original)
	cloned.TimeStamp = 0
	cloned.Data[0] = 9
	if original.TimeStamp != 100 || original.Data[0] != 1 {
		t.Fatalf("shared packet was mutated: %#v", original)
	}
}

// TestWriterProducesZeroBasedFLV 验证最终写出的FLV标签而不仅是内部模型使用连续零基准。
func TestWriterProducesZeroBasedFLV(t *testing.T) {
	response := newLockedResponseWriter()
	writer := NewWriter("live", "camera", "/live/camera.flv", response)
	packets := []*av.Packet{
		{IsVideo: true, TimeStamp: 0, Header: testVideoHeader{sequence: true}, Data: []byte{0x17}},
		{IsVideo: true, TimeStamp: 1_328_341, Header: testVideoHeader{keyFrame: true}, Data: []byte{0x17}},
		{IsVideo: true, TimeStamp: 1_328_381, Header: testVideoHeader{}, Data: []byte{0x27}},
	}
	for _, packet := range packets {
		if err := writer.Write(packet); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(time.Second)
	for len(response.bytes()) < 61 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	writer.Close(nil)
	writer.Wait()

	data := response.bytes()
	if len(data) < 61 {
		t.Fatalf("FLV output too short: %d", len(data))
	}
	if data[4] != 0x01 {
		t.Fatalf("video-only FLV flags = 0x%02x, want 0x01", data[4])
	}
	want := []uint32{0, 0, 40}
	position := 13
	for index, expected := range want {
		size := uint32(data[position+1])<<16 | uint32(data[position+2])<<8 | uint32(data[position+3])
		timestamp := uint32(data[position+7])<<24 | uint32(data[position+4])<<16 | uint32(data[position+5])<<8 | uint32(data[position+6])
		if timestamp != expected {
			t.Fatalf("tag %d timestamp = %d, want %d", index, timestamp, expected)
		}
		position += flvTagHeaderLength + int(size) + 4
	}
}

// TestWriterDeclaresAudioAndVideo 验证存在AAC和AVC初始化标签时文件头声明两种轨道。
func TestWriterDeclaresAudioAndVideo(t *testing.T) {
	response := newLockedResponseWriter()
	writer := NewWriter("live", "camera", "/live/camera.flv", response)
	packets := []*av.Packet{
		{IsAudio: true, Header: testAudioHeader{sequence: true}, Data: []byte{0xaf, 0x00}},
		{IsVideo: true, Header: testVideoHeader{sequence: true}, Data: []byte{0x17, 0x00}},
		{IsVideo: true, TimeStamp: 8_000, Header: testVideoHeader{keyFrame: true}, Data: []byte{0x17, 0x01}},
	}
	for _, packet := range packets {
		if err := writer.Write(packet); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(time.Second)
	for len(response.bytes()) < 13 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	writer.Close(nil)
	writer.Wait()
	data := response.bytes()
	if len(data) < 13 || data[4] != 0x05 {
		t.Fatalf("audio-video FLV flags = %#v, want 0x05", data)
	}
}
