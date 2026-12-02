package robot

import (
	"strings"
	"unicode"
)

// Fault names are control_center's own strings. Only RollBrushStucked,
// LeaveGround and CombinedBaseCleanWaterBoxUninstall have been seen on device.
var faultLabels = map[string]string{
	"LeaveGround":                         "Wheels off the ground",
	"RollBrushStucked":                    "Main brush stuck",
	"SideBrushStucked":                    "Side brush stuck",
	"RollWipeStucked":                     "Mop roller stuck",
	"RollWipeUninstalled":                 "Mop roller missing",
	"RollWipeLiftMotoFault":               "Mop lift motor fault",
	"WheelStucked":                        "Wheel stuck",
	"BumperStucked":                       "Bumper stuck",
	"RuningLidarStucked":                  "LiDAR stuck",
	"StaticLidarStucked":                  "LiDAR stuck",
	"FanFault":                            "Fan fault",
	"BatteryFault":                        "Battery fault",
	"DustBoxUninstalled":                  "Dust bin missing",
	"WaterTankUninstalled":                "Water tank missing",
	"SewageBoxFull":                       "Dirty water tank full",
	"SewageBoxUninstalled":                "Dirty water tank missing",
	"FrontObstacleAvoidanceAbnormal":      "Obstacle sensor fault",
	"CombinedBaseCleanWaterBoxEmpty":      "Dock clean water tank empty",
	"CombinedBaseCleanWaterBoxUninstall":  "Dock clean water tank missing",
	"CombinedBaseSewageWaterBoxFull":      "Dock dirty water tank full",
	"CombinedBaseSewageWaterBoxUninstall": "Dock dirty water tank missing",
	"CombinedBaseDustBagFull":             "Dock dust bag full",
	"CombinedBaseDustBagUninstall":        "Dock dust bag missing",
	"CombinedBaseAirPressureAbnormal":     "Dock air pressure abnormal",
}

// FaultLabel names a fault for people, falling back to splitting the
// CamelCase name for faults not in the table.
func FaultLabel(name string) string {
	if l, ok := faultLabels[name]; ok {
		return l
	}
	var sb strings.Builder
	for i, r := range name {
		if i > 0 && unicode.IsUpper(r) {
			sb.WriteByte(' ')
			r = unicode.ToLower(r)
		}
		sb.WriteRune(r)
	}
	return sb.String()
}
