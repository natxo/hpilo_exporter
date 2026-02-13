package redfish

// StorageCollection represents /Systems/1/Storage
type StorageCollection struct {
	Members []struct {
		OdataID string `json:"@odata.id"`
	} `json:"Members"`
}

// Storage represents a RAID controller
type Storage struct {
	Id     string `json:"Id"`
	Name   string `json:"Name"`
	Drives []struct {
		OdataID string `json:"@odata.id"`
	} `json:"Drives"`
	Volumes struct {
		OdataID string `json:"@odata.id"`
	} `json:"Volumes"`
}

// VolumeCollection holds all logical drives
type VolumeCollection struct {
	Members []struct {
		OdataID string `json:"@odata.id"`
	} `json:"Members"`
}

// Volume represents a logical drive
type Volume struct {
	Id     string `json:"Id"`
	Name   string `json:"Name"`
	Status struct {
		Health string `json:"Health"`
		State  string `json:"State"`
	} `json:"Status"`
	CapacityBytes int64  `json:"CapacityBytes"`
	RaidType      string `json:"RAIDType"`
}

// Drive represents a physical drive
type Drive struct {
	Id        string `json:"Id"`
	Name      string `json:"Name"`
	Model     string `json:"Model"`
	MediaType string `json:"MediaType"`
	Capacity  int64  `json:"CapacityBytes"`
	Protocol  string `json:"Protocol"`
	Status    struct {
		Health string `json:"Health"`
		State  string `json:"State"`
	} `json:"Status"`
	PredictedFailure bool    `json:"PredictedMediaLifeLeftPercent"`
	Temperature      float64 `json:"TemperatureCelsius"`
}
