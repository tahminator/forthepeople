package domain

import "time"

type PackageCarrier string

const (
	PackageCarrierUPS    PackageCarrier = "ups"
	PackageCarrierUSPS   PackageCarrier = "usps"
	PackageCarrierFedEx  PackageCarrier = "fedex"
	PackageCarrierDHL    PackageCarrier = "dhl"
	PackageCarrierAmazon PackageCarrier = "amazon"
	PackageCarrierOnTrac PackageCarrier = "ontrac"
	PackageCarrierPost   PackageCarrier = "post"
)

func (c PackageCarrier) Valid() bool {
	switch c {
	case PackageCarrierUPS, PackageCarrierUSPS, PackageCarrierFedEx, PackageCarrierDHL,
		PackageCarrierAmazon, PackageCarrierOnTrac, PackageCarrierPost:
		return true
	}

	return false
}

type PackageStage string

const (
	PackageStageUnknown   PackageStage = ""
	PackageStageLabel     PackageStage = "label"
	PackageStageTransit   PackageStage = "transit"
	PackageStageOut       PackageStage = "out"
	PackageStagePickup    PackageStage = "pickup"
	PackageStageDelivered PackageStage = "delivered"
	PackageStageProblem   PackageStage = "problem"
)

type PackageEvent struct {
	Description string
	Location    string
	OccurredAt  time.Time
}

type PackageStatus struct {
	Stage       PackageStage
	EstimatedOn string
	Events      []PackageEvent
}

type PackageTracking string

const (
	PackageTrackingLive          PackageTracking = "live"
	PackageTrackingNoUpdates     PackageTracking = "no_updates"
	PackageTrackingNotConfigured PackageTracking = "not_configured"
	PackageTrackingUnsupported   PackageTracking = "unsupported"
)

type PackageReport struct {
	Tracking  PackageTracking
	Status    PackageStatus
	CheckedAt time.Time
}
