package protos

type StreamPublisher struct {
	Key             string `json:"key"`
	Url             string `json:"url"`
	Clients         int    `json:"clients"`
	StreamId        uint32 `json:"streamId"`
	VideoTotalBytes uint64 `json:"videoBytes"`
	VideoSpeed      uint64 `json:"videoSpeed"`
	AudioTotalBytes uint64 `json:"audioBytes"`
	AudioSpeed      uint64 `json:"audioSpeed"`
}

type StreamPlayer struct {
	Key string `json:"key"`
	Url string `json:"Url"`
}

type LiveStream struct {
	Publishers []StreamPublisher `json:"publishers"`
	Players    []StreamPlayer    `json:"players"`
}
