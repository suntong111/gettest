package compat

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strings"
)

var (
	legacyFLV = regexp.MustCompile(`^/live/([A-Za-z0-9_-]+)\.flv$`)
	legacyHLS = regexp.MustCompile(`^/live/([A-Za-z0-9_-]+)\.m3u8$`)
)

func NewFLVProxy(upstream string) (http.Handler, error) {
	target, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	proxy.Transport = transport
	original := proxy.Director
	proxy.Director = func(request *http.Request) {
		original(request)
		if match := legacyFLV.FindStringSubmatch(request.URL.Path); len(match) == 2 {
			request.URL.Path = "/live/" + match[1] + ".live.flv"
		}
	}
	proxy.ModifyResponse = correctFLVTrackFlags
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		http.Error(w, "media upstream unavailable", http.StatusBadGateway)
	}
	return proxy, nil
}

const (
	flvHeaderSize      = 9
	flvPreviousTagSize = 4
	flvTagHeaderSize   = 11
	flvTrackProbeTags  = 8
	flvTrackProbeLimit = 512 << 10
	flvAudioTrackFlag  = 0x04
	flvVideoTrackFlag  = 0x01
)

// correctFLVTrackFlags 根据首批真实媒体标签修正ZLM固定文件头。
// 现有mpegts.js会严格等待文件头声明的每一种轨道；视频源没有音频标签时，
// 固定的audio+video标志会让前端永久等待不存在的音轨。
func correctFLVTrackFlags(response *http.Response) error {
	if response.StatusCode != http.StatusOK || response.Body == nil {
		return nil
	}
	buffer := bytes.NewBuffer(nil)
	header := make([]byte, flvHeaderSize+flvPreviousTagSize)
	if _, err := io.ReadFull(response.Body, header); err != nil {
		buffer.Write(header)
		response.Body = &joinedReadCloser{Reader: io.MultiReader(buffer, response.Body), Closer: response.Body}
		return nil
	}
	buffer.Write(header)
	if string(header[:3]) != "FLV" {
		response.Body = &joinedReadCloser{Reader: io.MultiReader(buffer, response.Body), Closer: response.Body}
		return nil
	}

	hasAudio, hasVideo, mediaTags := false, false, 0
	for buffer.Len() < flvTrackProbeLimit && mediaTags < flvTrackProbeTags && !(hasAudio && hasVideo) {
		tagHeader := make([]byte, flvTagHeaderSize)
		if _, err := io.ReadFull(response.Body, tagHeader); err != nil {
			break
		}
		dataSize := int(tagHeader[1])<<16 | int(tagHeader[2])<<8 | int(tagHeader[3])
		if dataSize < 0 || dataSize > flvTrackProbeLimit-buffer.Len()-flvTagHeaderSize-flvPreviousTagSize {
			buffer.Write(tagHeader)
			break
		}
		tagTail := make([]byte, dataSize+flvPreviousTagSize)
		if _, err := io.ReadFull(response.Body, tagTail); err != nil {
			buffer.Write(tagHeader)
			buffer.Write(tagTail)
			break
		}
		buffer.Write(tagHeader)
		buffer.Write(tagTail)
		switch tagHeader[0] {
		case 8:
			// AAC packet type 0只是ZLM生成的sequence header；没有后续AAC raw
			// 标签时不能据此声明音轨。
			if dataSize < 2 || tagTail[0]>>4 != 10 || tagTail[1] != 0 {
				hasAudio = true
				mediaTags++
			}
		case 9:
			// AVC/HEVC packet type 0只是解码配置，等待真实NALU标签再确认视频轨。
			codecID := byte(0)
			if dataSize > 0 {
				codecID = tagTail[0] & 0x0f
			}
			if dataSize < 2 || (codecID != 7 && codecID != 12) || tagTail[1] != 0 {
				hasVideo = true
				mediaTags++
			}
		}
	}
	flags := byte(0)
	if hasAudio {
		flags |= flvAudioTrackFlag
	}
	if hasVideo {
		flags |= flvVideoTrackFlag
	}
	if flags != 0 {
		buffer.Bytes()[4] = flags
	}
	response.ContentLength = -1
	response.Header.Del("Content-Length")
	response.Body = &joinedReadCloser{Reader: io.MultiReader(buffer, response.Body), Closer: response.Body}
	return nil
}

type joinedReadCloser struct {
	io.Reader
	io.Closer
}

func NewHLSProxy(upstream string) (http.Handler, error) {
	target, err := url.Parse(upstream)
	if err != nil {
		return nil, err
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	proxy.Transport = transport
	original := proxy.Director
	proxy.Director = func(request *http.Request) {
		original(request)
		if match := legacyHLS.FindStringSubmatch(request.URL.Path); len(match) == 2 {
			request.Header.Set("X-WebMims-Legacy-HLS-Stream", match[1])
			request.URL.Path = "/live/" + match[1] + "/hls.m3u8"
		}
	}
	proxy.ModifyResponse = func(response *http.Response) error {
		stream := response.Request.Header.Get("X-WebMims-Legacy-HLS-Stream")
		if stream == "" || response.StatusCode != http.StatusOK {
			return nil
		}
		body, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
		response.Body.Close()
		if err != nil {
			return err
		}
		lines := strings.Split(string(body), "\n")
		for index, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" && !strings.HasPrefix(trimmed, "#") && !strings.Contains(trimmed, "://") && !strings.HasPrefix(trimmed, "/") {
				lines[index] = stream + "/" + trimmed
			}
		}
		body = []byte(strings.Join(lines, "\n"))
		response.Body = io.NopCloser(bytes.NewReader(body))
		response.ContentLength = int64(len(body))
		response.Header.Set("Content-Length", fmt.Sprintf("%d", len(body)))
		return nil
	}
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, _ error) {
		http.Error(w, "media upstream unavailable", http.StatusBadGateway)
	}
	return proxy, nil
}
