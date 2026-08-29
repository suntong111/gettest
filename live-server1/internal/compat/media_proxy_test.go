package compat

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func flvTag(tagType byte, payload []byte) []byte {
	tag := make([]byte, 11+len(payload)+4)
	tag[0] = tagType
	tag[1] = byte(len(payload) >> 16)
	tag[2] = byte(len(payload) >> 8)
	tag[3] = byte(len(payload))
	copy(tag[11:], payload)
	binary.BigEndian.PutUint32(tag[11+len(payload):], uint32(11+len(payload)))
	return tag
}

func testFLV(tags ...[]byte) []byte {
	result := []byte{'F', 'L', 'V', 1, 5, 0, 0, 0, 9, 0, 0, 0, 0}
	return append(result, bytes.Join(tags, nil)...)
}

func TestLegacyFLVPathRewrite(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, r.URL.Path)
	}))
	defer upstream.Close()
	handler, _ := NewFLVProxy(upstream.URL)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/live/camera-1.flv", nil))
	if response.Body.String() != "/live/camera-1.live.flv" {
		t.Fatalf("unexpected upstream path %q", response.Body.String())
	}
}

func TestFLVTrackFlagsFollowRealVideoTags(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(testFLV(flvTag(18, []byte{0}), flvTag(9, []byte{0x17, 0, 0, 0, 0}), flvTag(8, []byte{0xaf, 0}), flvTag(9, []byte{0x27, 1, 0, 0, 0})))
	}))
	defer upstream.Close()
	handler, _ := NewFLVProxy(upstream.URL)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/live/camera-1.flv", nil))
	if response.Body.Bytes()[4] != flvVideoTrackFlag {
		t.Fatalf("video-only FLV flag = %#x", response.Body.Bytes()[4])
	}
}

func TestFLVTrackFlagsKeepRealAudioAndVideo(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(testFLV(flvTag(9, []byte{0x17, 1}), flvTag(8, []byte{0xaf, 1})))
	}))
	defer upstream.Close()
	handler, _ := NewFLVProxy(upstream.URL)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/live/camera-1.flv", nil))
	if response.Body.Bytes()[4] != flvAudioTrackFlag|flvVideoTrackFlag {
		t.Fatalf("audio-video FLV flag = %#x", response.Body.Bytes()[4])
	}
}

func TestLegacyHLSManifestRewrite(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/live/camera-1/hls.m3u8" {
			t.Fatalf("unexpected upstream path %q", r.URL.Path)
		}
		_, _ = io.WriteString(w, "#EXTM3U\n#EXTINF:2,\nhls-1.ts\n")
	}))
	defer upstream.Close()
	handler, _ := NewHLSProxy(upstream.URL)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/live/camera-1.m3u8", nil))
	if !strings.Contains(response.Body.String(), "camera-1/hls-1.ts") {
		t.Fatalf("manifest was not made compatible: %q", response.Body.String())
	}
}
