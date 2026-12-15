package kiosk

import (
	"github.com/raceresult/go-model/datetime"
)

// Step.Type values
const (
	TypeSearch      = "search"
	TypeEdit        = "edit"
	TypeCertificate = "certificateset"
)

// Kiosk represents all settings of a kiosk
type Kiosk struct {
	Name                 string
	Key                  string
	Enabled              bool
	EnabledFrom          datetime.DateTime
	EnabledTo            datetime.DateTime
	TransponderMode      int
	AcceptedTransponders int
	IgnoreBibRanges      bool
	AutoFinish           bool
	IdleTimeout          int
	Fullscreen           bool
	CSS                  string
	Title                string
	Steps                []Step
	AfterSave            []AfterSave
}

type Step struct {
	Type  string
	Label string

	Title         string
	Text          string
	OnlyShowIf    string
	DisplayFields []DisplayField

	// type specific settings
	SearchStep
	EditStep
	CertificateSetStep

	Settings map[string]interface{} // search step: Filter, Placeholder, AutoSel1
}

// SearchStep contains the settings of a search step
type SearchStep struct {
	SearchFields []SearchField `json:",omitempty"`
}

// EditStep contains the settings of an edit step
type EditStep struct {
	EditFields []EditField `json:",omitempty"`
}

// CertificateSetStep contains the settings of a certificate set step
type CertificateSetStep struct {
	CertificateSets   []CertificateSet `json:",omitempty"`
	NoCertificateText string           `json:",omitempty"` // expression for the message if no certificate is available
}

type AfterSave struct {
	Type        string
	Value       string
	Destination string
	Filter      string
	Printer     string
	Flags       []string
}

type DisplayField struct {
	Type  string
	Value string
	Label string
}

type EditField struct {
	Label          string
	Field          string
	Special        string
	Mandatory      bool
	ValidationRule string
	ValidationMsg  string
	EventTools     string
}

// CertificateSet.Mode values
const (
	ModeShowOnly  = ""
	ModeShowPrint = "showprint"
	ModePrintOnly = "print"
)

// CertificateSet.Printer values
const (
	PrinterDefault = ""
	PrinterSelect  = "<Select>"
)

// print flags of AfterSave and CertificateSet
const (
	FlagNoAutoRotate  = "NoAutoRotate"
	FlagPrintAllPages = "PrintAllPages"
)

type CertificateSet struct {
	Name     string
	Inactive bool
	Contest  int // 0 = all contests
	Mode     string
	Printer  string
	Flags    []string
}

type SearchField struct {
	Field    string
	Hide     bool // legacy
	Function string
}
