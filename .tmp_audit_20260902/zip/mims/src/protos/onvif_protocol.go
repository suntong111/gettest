package protos

import (
	"encoding/xml"

	"github.com/yakovlevdmv/goonvif/Device"
	//	"github.com/yakovlevdmv/goonvif/Event"
	"github.com/yakovlevdmv/goonvif/Media"
	"github.com/yakovlevdmv/goonvif/PTZ"
	"github.com/yakovlevdmv/goonvif/Replay"
	"github.com/yakovlevdmv/goonvif/Search"
)

// =============================================================================

type GetPresetsRes struct {
	XMLName xml.Name       `xml:"Envelope"`
	Body    GetPresetsBody `xml:"Body"`
}

type GetPresetsBody struct {
	XMLName            xml.Name               `xml:"Body"`
	GetPresetsResponse PTZ.GetPresetsResponse `xml:"GetPresetsResponse"`
}

type SetPresetRes struct {
	XMLName xml.Name      `xml:"Envelope"`
	Body    SetPresetBody `xml:"Body"`
}

type SetPresetBody struct {
	XMLName           xml.Name              `xml:"Body"`
	SetPresetResponse PTZ.SetPresetResponse `xml:"SetPresetResponse"`
}

type GetDeviceInformationRes struct {
	XMLName xml.Name          `xml:"Envelope"`
	Body    GetDeviceInfoBody `xml:"Body"`
}

type GetDeviceInfoBody struct {
	XMLName           xml.Name                            `xml:"Body"`
	GetDeviceInfoResp Device.GetDeviceInformationResponse `xml:"GetDeviceInformationResponse"`
}

type GetSnapshotUriRes struct {
	XMLName xml.Name           `xml:"Envelope"`
	Body    GetSnapshotUriBody `xml:"Body"`
}

type GetSnapshotUriBody struct {
	XMLName         xml.Name                     `xml:"Body"`
	GetSnapshotResp Media.GetSnapshotUriResponse `xml:"GetSnapshotUriResponse"`
}

type GetStreamUriRes struct {
	XMLName xml.Name         `xml:"Envelope"`
	Body    GetStreamUriBody `xml:"Body"`
}

type GetStreamUriBody struct {
	XMLName       xml.Name                   `xml:"Body"`
	GetStreamResp Media.GetStreamUriResponse `xml:"GetStreamUriResponse"`
}

type GetRecordingSummaryRes struct {
	XMLName xml.Name                `xml:"Envelope"`
	Body    GetRecordingSummaryBody `xml:"Body"`
}

type GetRecordingSummaryBody struct {
	XMLName                 xml.Name                           `xml:"Body"`
	GetRecordingSummaryResp Search.GetRecordingSummaryResponse `xml:"GetRecordingSummaryResponse"`
}

type FindRecordingsRes struct {
	XMLName xml.Name           `xml:"Envelope"`
	Body    FindRecordingsBody `xml:"Body"`
}

type FindRecordingsBody struct {
	XMLName            xml.Name                      `xml:"Body"`
	FindRecordingsResp Search.FindRecordingsResponse `xml:"FindRecordingsResponse"`
}

type GetRecordingSearchResultsRes struct {
	XMLName xml.Name                      `xml:"Envelope"`
	Body    GetRecordingSearchResultsBody `xml:"Body"`
}

type GetRecordingSearchResultsBody struct {
	XMLName                       xml.Name                                 `xml:"Body"`
	GetRecordingSearchResultsResp Search.GetRecordingSearchResultsResponse `xml:"GetRecordingSearchResultsResponse"`
}

type GetReplayUriRes struct {
	XMLName xml.Name         `xml:"Envelope"`
	Body    GetReplayUriBody `xml:"Body"`
}

type GetReplayUriBody struct {
	XMLName          xml.Name                    `xml:"Body"`
	GetReplayUriResp Replay.GetReplayUriResponse `xml:"GetReplayUriResponse"`
}

type GetProfilesRes struct {
	XMLName xml.Name        `xml:"Envelope"`
	Body    GetProfilesBody `xml:"Body"`
}

type GetProfilesBody struct {
	XMLName         xml.Name                  `xml:"Body"`
	GetProfilesResp Media.GetProfilesResponse `xml:"GetProfilesResponse"`
}

type CreatePullPointSubscriptionRes struct {
	XMLName xml.Name                        `xml:"Envelope"`
	Body    CreatePullPointSubscriptionBody `xml:"Body"`
}

type CreatePullPointSubscriptionBody struct {
	XMLName                         xml.Name                            `xml:"Body"`
	CreatePullPointSubscriptionResp CreatePullPointSubscriptionResponse `xml:"CreatePullPointSubscriptionResponse"`
}

type CreatePullPointSubscriptionResponse struct {
	XMLName               xml.Name              `xml:"CreatePullPointSubscriptionResponse"`
	SubscriptionReference EndpointReferenceType `xml:"SubscriptionReference"`
	CurrentTime           string                `xml:"CurrentTime"`
	TerminationTime       string                `xml:"TerminationTime"`
}

type EndpointReferenceType struct {
	XMLName xml.Name `xml:"SubscriptionReference"`
	Address string   `xml:"Address"`
}

type GetOSDsRes struct {
	XMLName xml.Name       `xml:"Envelope"`
	Body    GetOSDsResBody `xml:"Body"`
}

type GetOSDsResBody struct {
	XMLName     xml.Name              `xml:"Body"`
	GetOSDsResp Media.GetOSDsResponse `xml:"GetOSDsResponse"`
}

type CreateOSDsRes struct {
	XMLName xml.Name          `xml:"Envelope"`
	Body    CreateOSDsResBody `xml:"Body"`
}

type CreateOSDsResBody struct {
	XMLName        xml.Name                `xml:"Body"`
	CreateOSDsResp Media.CreateOSDResponse `xml:"CreateOSDResponse"`
}

//---------------------------------------------------------

type SetAuxiliaryRes struct {
	XMLName xml.Name         `xml:"Envelope"`
	Body    SetAuxiliaryBody `xml:"Body"`
}

type SetAuxiliaryBody struct {
	XMLName              xml.Name                            `xml:"Body"`
	SetAuxiliaryResponse Device.SendAuxiliaryCommandResponse `xml:"SendAuxiliaryCommandResponse"`
}
