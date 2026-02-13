package redfish

// HPE OEM Controller fields
type HpeControllerOEM struct {
	CacheModuleStatus struct {
		Health string `json:"Health"`
		State  string `json:"State"`
	} `json:"CacheModuleStatus"`

	CacheRatio struct {
		ReadPercent  int `json:"ReadPercent"`
		WritePercent int `json:"WritePercent"`
	} `json:"CacheRatio"`

	TemperatureCelsius float64 `json:"TemperatureCelsius"`
	FirmwareVersion    string  `json:"FirmwareVersion"`
}

type ExtendedController struct {
	Oem struct {
		Hpe HpeControllerOEM `json:"Hpe"`
	} `json:"Oem"`
}

// Logical drive extended metrics
type HpeVolumeOEM struct {
	RebuildProgressPercent          int `json:"RebuildProgressPercent"`
	BackgroundInitializationPercent int `json:"BackgroundInitializationPercent"`
	ExpandProgressPercent           int `json:"ExpandProgressPercent"`
	IOPS                            int `json:"CurrentIOPS"`
}

type ExtendedVolume struct {
	Oem struct {
		Hpe HpeVolumeOEM `json:"Hpe"`
	} `json:"Oem"`
}

// Physical drive extended metrics
type HpeDriveOEM struct {
	MediaLifeLeftPercent int    `json:"MediaLifeLeftPercent"`
	PowerOnHours         int    `json:"PowerOnHours"`
	FirmwareVersion      string `json:"FirmwareVersion"`
	PatrolReadStatus     string `json:"PatrolReadStatus"`
}

type ExtendedDrive struct {
	Oem struct {
		Hpe HpeDriveOEM `json:"Hpe"`
	} `json:"Oem"`
}
