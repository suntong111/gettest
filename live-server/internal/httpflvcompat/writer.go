// Package httpflvcompat 提供面向浏览器晚加入场景的零基准HTTP-FLV输出。
package httpflvcompat

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gwuhaolin/livego/av"
	"github.com/gwuhaolin/livego/protocol/amf"
	"github.com/gwuhaolin/livego/utils/pio"
	"github.com/gwuhaolin/livego/utils/uid"
)

const (
	flvTagHeaderLength = 11
	packetQueueLength  = 1024
)

var errWriterClosed = errors.New("http-flv writer closed")

// Writer 把 LiveGo Packet 写成 HTTP-FLV，并为每个新客户端建立独立的零基准时间轴。
type Writer struct {
	av.RWBaser
	uid        string
	app        string
	title      string
	url        string
	response   http.ResponseWriter
	queue      chan *av.Packet
	closed     chan struct{}
	done       chan struct{}
	closeOnce  sync.Once
	headerSent bool
	normalizer packetNormalizer
}

// NewWriter 创建HTTP-FLV客户端；文件头等待真实音视频轨道确定后再写入。
func NewWriter(app, title, url string, response http.ResponseWriter) *Writer {
	writer := &Writer{
		RWBaser:  av.NewRWBaser(10 * time.Second),
		uid:      uid.NewId(),
		app:      app,
		title:    title,
		url:      url,
		response: response,
		queue:    make(chan *av.Packet, packetQueueLength),
		closed:   make(chan struct{}),
		done:     make(chan struct{}),
	}
	go writer.sendPackets()
	return writer
}

// Write 复制共享流数据后入队，避免为当前客户端改时间戳时污染其他播放器。
func (w *Writer) Write(packet *av.Packet) error {
	if packet == nil {
		return nil
	}
	cloned := clonePacket(packet)
	select {
	case <-w.closed:
		return errWriterClosed
	case w.queue <- cloned:
		return nil
	default:
		return fmt.Errorf("http-flv packet queue is full")
	}
}

// Wait 等待客户端断开或媒体流关闭。
func (w *Writer) Wait() { <-w.done }

// Close 幂等关闭当前HTTP-FLV客户端。
func (w *Writer) Close(error) {
	w.closeOnce.Do(func() { close(w.closed) })
}

// Info 返回LiveGo共享流注册所需的客户端身份。
func (w *Writer) Info() av.Info {
	return av.Info{UID: w.uid, URL: w.url, Key: w.app + "/" + w.title, Inter: true}
}

// sendPackets 顺序执行时间戳归一化和FLV封装。
func (w *Writer) sendPackets() {
	defer close(w.done)
	for {
		select {
		case packet := <-w.queue:
			if err := w.writeNormalized(packet); err != nil {
				w.closeOnce.Do(func() { close(w.closed) })
				return
			}
		case <-w.closed:
			return
		}
	}
}

// writeNormalized 可能暂存初始化标签，直到首个媒体帧确定客户端时间基准。
func (w *Writer) writeNormalized(packet *av.Packet) error {
	normalizedPackets := w.normalizer.push(packet)
	if len(normalizedPackets) == 0 {
		return nil
	}
	if !w.headerSent {
		if err := w.writeFLVHeader(normalizedPackets); err != nil {
			return err
		}
		w.headerSent = true
	}
	for _, normalized := range normalizedPackets {
		if err := w.writeFLVTag(normalized); err != nil {
			return err
		}
	}
	return nil
}

// writeFLVHeader 根据首批缓存包的真实轨道写FLV音视频标志，避免播放器等待不存在的音频轨。
func (w *Writer) writeFLVHeader(packets []*av.Packet) error {
	var flags byte
	for _, packet := range packets {
		if packet.IsAudio {
			flags |= 0x04
		}
		if packet.IsVideo {
			flags |= 0x01
		}
	}
	if flags == 0 {
		return fmt.Errorf("FLV media track is missing")
	}
	_, err := w.response.Write([]byte{'F', 'L', 'V', 0x01, flags, 0x00, 0x00, 0x00, 0x09, 0x00, 0x00, 0x00, 0x00})
	return err
}

// writeFLVTag 把一个已归一化Packet编码成标准FLV Tag。
func (w *Writer) writeFLVTag(packet *av.Packet) error {
	typeID := uint8(av.TAG_VIDEO)
	if packet.IsMetadata {
		typeID = av.TAG_SCRIPTDATAAMF0
		data, err := amf.MetaDataReform(packet.Data, amf.DEL)
		if err != nil {
			return fmt.Errorf("normalize FLV metadata: %w", err)
		}
		packet.Data = data
	} else if packet.IsAudio {
		typeID = av.TAG_AUDIO
	}

	header := make([]byte, flvTagHeaderLength)
	pio.PutU8(header[0:1], typeID)
	pio.PutI24BE(header[1:4], int32(len(packet.Data)))
	pio.PutI24BE(header[4:7], int32(packet.TimeStamp&0x00ffffff))
	pio.PutU8(header[7:8], uint8(packet.TimeStamp>>24))
	if _, err := w.response.Write(header); err != nil {
		return err
	}
	if _, err := w.response.Write(packet.Data); err != nil {
		return err
	}
	pio.PutI32BE(header[:4], int32(len(packet.Data)+flvTagHeaderLength))
	if _, err := w.response.Write(header[:4]); err != nil {
		return err
	}
	w.SetPreTime()
	return nil
}

// packetNormalizer 把晚加入客户端收到的初始化标签和首个缓存GOP统一到同一时间基准。
type packetNormalizer struct {
	baseSet bool
	base    uint32
	pending []*av.Packet
}

// push 在首个真实媒体帧到达前暂存metadata及音视频sequence header。
func (n *packetNormalizer) push(packet *av.Packet) []*av.Packet {
	if !n.baseSet {
		if isInitializationPacket(packet) {
			n.pending = append(n.pending, packet)
			return nil
		}
		n.baseSet = true
		n.base = packet.TimeStamp
		result := make([]*av.Packet, 0, len(n.pending)+1)
		for _, pending := range n.pending {
			pending.TimeStamp = 0
			result = append(result, pending)
		}
		n.pending = nil
		packet.TimeStamp = 0
		return append(result, packet)
	}
	packet.TimeStamp = subtractTimestamp(packet.TimeStamp, n.base)
	return []*av.Packet{packet}
}

// isInitializationPacket 判断metadata、AAC sequence header和AVC sequence header。
func isInitializationPacket(packet *av.Packet) bool {
	if packet.IsMetadata {
		return true
	}
	if packet.IsVideo {
		header, ok := packet.Header.(av.VideoPacketHeader)
		return ok && header.IsSeq()
	}
	if packet.IsAudio {
		header, ok := packet.Header.(av.AudioPacketHeader)
		return ok && header.SoundFormat() == av.SOUND_AAC && header.AACPacketType() == av.AAC_SEQHDR
	}
	return false
}

// subtractTimestamp 使用饱和减法，避免设备时间戳回跳产生uint32下溢。
func subtractTimestamp(timestamp, base uint32) uint32 {
	if timestamp <= base {
		return 0
	}
	return timestamp - base
}

// clonePacket 深复制Data切片，确保metadata重写和时间戳调整只影响当前客户端。
func clonePacket(packet *av.Packet) *av.Packet {
	cloned := *packet
	cloned.Data = append([]byte(nil), packet.Data...)
	return &cloned
}
