// Package voice implements VDM voice-file and intercom compatibility behavior.
package voice

import "time"

// File is one uploaded PCM file. FileName is the generated ID used by the original API.
type File struct {
	FileName   string    `json:"fileName"`
	Desc       string    `json:"desc"`
	CreateTime time.Time `json:"createTime"`
}

// Device is the device-side SDK connection description sent by the existing Vue code.
// Manufactor intentionally keeps the spelling used by the original binary and frontend.
type Device struct {
	IP         string `json:"ip"`
	Port       int    `json:"port"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	Manufactor string `json:"manufactor"`
	Channel    int    `json:"chn"`
}

// PlayRequest controls talk, broadcast, or stored-file broadcast.
type PlayRequest struct {
	Method   string   `json:"method"`
	Device   []Device `json:"device"`
	FileName string   `json:"fileName"`
	Loop     int      `json:"loop"`
}

// PlaybackRequest retains the fields recovered from the stripped binary.
type PlaybackRequest struct {
	Device    Device `json:"device"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Format    string `json:"format"`
}
