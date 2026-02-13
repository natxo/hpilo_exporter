package collector

import (
	"context"

	"hpilo-exporter/internal/redfish"

	"github.com/prometheus/client_golang/prometheus"
)

// Prometheus metrics (simplified here for brevity)
var (
	raidLogicalHealth = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "hpilo_raid_logical_drive_health",
			Help: "Logical drive health (1=OK)",
		},
		[]string{"host", "controller", "volume", "raid"},
	)

	raidLogicalSize = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "hpilo_raid_logical_drive_bytes",
			Help: "Logical drive size",
		},
		[]string{"host", "controller", "volume"},
	)

	raidPhysicalHealth = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "hpilo_raid_physical_drive_health",
			Help: "Physical drive health",
		},
		[]string{"host", "controller", "drive", "model"},
	)

	raidPhysicalTemp = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "hpilo_raid_physical_drive_temperature_celsius",
			Help: "Drive temperature",
		},
		[]string{"host", "controller", "drive"},
	)

	raidPredictFailure = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "hpilo_raid_physical_drive_predictive_failure",
			Help: "Drive predictive failure (1=true)",
		},
		[]string{"host", "controller", "drive"},
	)

	// Extended metrics: rebuild, BG init, expand, cache, SSD wear
	controllerTemp            = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "hpilo_raid_controller_temperature_celsius", Help: "Controller temperature"}, []string{"host", "controller"})
	controllerCacheHealth     = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "hpilo_raid_controller_cache_health", Help: "Cache module health"}, []string{"host", "controller"})
	controllerCacheRatioRead  = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "hpilo_raid_controller_cache_read_percent", Help: "Cache read %"}, []string{"host", "controller"})
	controllerCacheRatioWrite = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "hpilo_raid_controller_cache_write_percent", Help: "Cache write %"}, []string{"host", "controller"})

	raidRebuildPercent = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "hpilo_raid_logical_rebuild_percent", Help: "Logical drive rebuild %"}, []string{"host", "controller", "volume"})
	raidBGInitPercent  = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "hpilo_raid_logical_background_init_percent", Help: "Background initialization %"}, []string{"host", "controller", "volume"})
	raidExpandPercent  = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "hpilo_raid_logical_expand_percent", Help: "Expand/reshape %"}, []string{"host", "controller", "volume"})
	raidIOPS           = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "hpilo_raid_logical_iops", Help: "Logical drive IOPS"}, []string{"host", "controller", "volume"})
	driveWear          = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "hpilo_raid_drive_media_life_left_percent", Help: "SSD wear %"}, []string{"host", "controller", "drive"})
	drivePowerOnHours  = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "hpilo_raid_drive_power_on_hours", Help: "Drive power-on hours"}, []string{"host", "controller", "drive"})
)

// collectRaid collects all RAID metrics
func collectRaid(ctx context.Context, client *redfish.Client, host string, ch chan<- prometheus.Metric) error {
	var storageCollection redfish.StorageCollection
	if err := client.Get(ctx, "/redfish/v1/Systems/1/Storage", &storageCollection); err != nil {
		return err
	}

	for _, member := range storageCollection.Members {
		var storage redfish.Storage
		if err := client.Get(ctx, member.OdataID, &storage); err != nil {
			continue
		}

		controllerName := storage.Name

		// Logical Drives
		if storage.Volumes.OdataID != "" {
			var vols redfish.VolumeCollection
			if err := client.Get(ctx, storage.Volumes.OdataID, &vols); err == nil {
				for _, v := range vols.Members {
					var volume redfish.Volume
					if err := client.Get(ctx, v.OdataID, &volume); err != nil {
						continue
					}

					health := 0.0
					if volume.Status.Health == "OK" {
						health = 1
					}

					raidLogicalHealth.WithLabelValues(host, controllerName, volume.Name, volume.RaidType).Set(health)
					raidLogicalSize.WithLabelValues(host, controllerName, volume.Name).Set(float64(volume.CapacityBytes))

					// Extended logical metrics
					var extVol redfish.ExtendedVolume
					if err := client.Get(ctx, v.OdataID, &extVol); err == nil {
						raidRebuildPercent.WithLabelValues(host, controllerName, volume.Name).Set(float64(extVol.Oem.Hpe.RebuildProgressPercent))
						raidBGInitPercent.WithLabelValues(host, controllerName, volume.Name).Set(float64(extVol.Oem.Hpe.BackgroundInitializationPercent))
						raidExpandPercent.WithLabelValues(host, controllerName, volume.Name).Set(float64(extVol.Oem.Hpe.ExpandProgressPercent))
						raidIOPS.WithLabelValues(host, controllerName, volume.Name).Set(float64(extVol.Oem.Hpe.IOPS))
					}
				}
			}
		}

		// Physical Drives
		for _, d := range storage.Drives {
			var drive redfish.Drive
			if err := client.Get(ctx, d.OdataID, &drive); err != nil {
				continue
			}

			health := 0.0
			if drive.Status.Health == "OK" {
				health = 1
			}
			raidPhysicalHealth.WithLabelValues(host, controllerName, drive.Name, drive.Model).Set(health)

			if drive.Temperature > 0 {
				raidPhysicalTemp.WithLabelValues(host, controllerName, drive.Name).Set(drive.Temperature)
			}

			pf := 0.0
			if drive.PredictedFailure {
				pf = 1
			}
			raidPredictFailure.WithLabelValues(host, controllerName, drive.Name).Set(pf)

			// Extended physical metrics
			var extDrive redfish.ExtendedDrive
			if err := client.Get(ctx, d.OdataID, &extDrive); err == nil {
				driveWear.WithLabelValues(host, controllerName, drive.Name).Set(float64(extDrive.Oem.Hpe.MediaLifeLeftPercent))
				drivePowerOnHours.WithLabelValues(host, controllerName, drive.Name).Set(float64(extDrive.Oem.Hpe.PowerOnHours))
			}
		}

		// Extended controller metrics
		var extController redfish.ExtendedController
		if err := client.Get(ctx, member.OdataID, &extController); err == nil {
			h := 0.0
			if extController.Oem.Hpe.CacheModuleStatus.Health == "OK" {
				h = 1
			}
			controllerCacheHealth.WithLabelValues(host, controllerName).Set(h)
			controllerTemp.WithLabelValues(host, controllerName).Set(extController.Oem.Hpe.TemperatureCelsius)
			controllerCacheRatioRead.WithLabelValues(host, controllerName).Set(float64(extController.Oem.Hpe.CacheRatio.ReadPercent))
			controllerCacheRatioWrite.WithLabelValues(host, controllerName).Set(float64(extController.Oem.Hpe.CacheRatio.WritePercent))
		}
	}

	return nil
}
