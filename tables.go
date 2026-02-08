package main

// TagDefinition defines a tag with mqtt topic and conversion function.
type TagDefinition struct {
	TagName      string
	Convert      func(rawTable []uint16) interface{}
	NeededValues int
	lastValue    interface{}
}

// MultipleTagDefinition defines a tag with multiple mqtt topics and conversions.
type MultipleTagDefinition struct {
	Definitions []struct {
		TagName string
		Convert func(rawTable []uint16) interface{}
	}
	NeededValues int
	lastValues   []interface{}
}

// WriteTagDefinition defines a tag to write with address and conversion function.
type WriteTagDefinition struct {
	Address uint16
	Convert func(value string) []uint16
}

// Zone defines a contiguous block of registers to read.
type Zone struct {
	Address  uint16
	Quantity uint16
}

var (
	ReadTable  map[uint16]interface{}
	WriteTable map[string]*WriteTagDefinition
	ZoneTable  []Zone
)

func init() {
	ZoneTable = []Zone{
		{Address: 231, Quantity: 20},
		{Address: 507, Quantity: 4},
		{Address: 471, Quantity: 10},
		{Address: 600, Quantity: 21},
		{Address: 637, Quantity: 24},
		{Address: 721, Quantity: 4},
		{Address: 788, Quantity: 9},
	}

	ReadTable = map[uint16]interface{}{
		3:  &TagDefinition{TagName: "boiler/version", Convert: unit, NeededValues: 1},
		4:  &TagDefinition{TagName: "boiler/time", Convert: hoursMinutes, NeededValues: 2},
		6:  &TagDefinition{TagName: "boiler/dayofweek", Convert: unit, NeededValues: 1},
		7:  &TagDefinition{TagName: "outside/temperature", Convert: tenth, NeededValues: 1},
		8:  &TagDefinition{TagName: "boiler/summer-setpoint", Convert: tenth, NeededValues: 1},
		9:  &TagDefinition{TagName: "outside/antifreeze", Convert: tenth, NeededValues: 1},
		10: &TagDefinition{TagName: "boiler/decrease-mode", Convert: decreaseEnglish, NeededValues: 1},
		11: &TagDefinition{TagName: "boiler/pump-postrun", Convert: unit, NeededValues: 1},
		12: &TagDefinition{TagName: "boiler/auto-adaptative", Convert: offOn, NeededValues: 1},
		14: &TagDefinition{TagName: "zone-a/day-target-temperature", Convert: tenth, NeededValues: 1},
		15: &TagDefinition{TagName: "zone-a/night-target-temperature", Convert: tenth, NeededValues: 1},
		16: &TagDefinition{TagName: "zone-a/antifreeze-target-temperature", Convert: tenth, NeededValues: 1},
		17: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "zone-a/mode", Convert: derogBitEnglish},
				{TagName: "zone-a/mode-raw", Convert: unit},
				{TagName: "zone-a/mode-simple", Convert: derogBitSimpleEnglish},
			},
			NeededValues: 1,
		},
		18: &TagDefinition{TagName: "zone-a/temperature", Convert: tenth, NeededValues: 1},
		19: &TagDefinition{TagName: "zone-a/sensor-influence", Convert: unit, NeededValues: 1},
		20: &TagDefinition{TagName: "zone-a/curve", Convert: tenth, NeededValues: 1},
		21: &TagDefinition{TagName: "zone-a/calculated-temperature", Convert: tenth, NeededValues: 1},
		23: &TagDefinition{TagName: "zone-b/day-target-temperature", Convert: tenth, NeededValues: 1},
		24: &TagDefinition{TagName: "zone-b/night-target-temperature", Convert: tenth, NeededValues: 1},
		25: &TagDefinition{TagName: "zone-b/antifreeze-target-temperature", Convert: tenth, NeededValues: 1},
		26: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "zone-b/mode", Convert: derogBitEnglish},
				{TagName: "zone-b/mode-raw", Convert: unit},
				{TagName: "zone-b/mode-simple", Convert: derogBitSimpleEnglish},
			},
			NeededValues: 1,
		},
		27: &TagDefinition{TagName: "zone-b/temperature", Convert: tenth, NeededValues: 1},
		28: &TagDefinition{TagName: "zone-b/sensor-influence", Convert: unit, NeededValues: 1},
		29: &TagDefinition{TagName: "zone-b/curve", Convert: tenth, NeededValues: 1},
		30: &TagDefinition{TagName: "zone-b/water-min-temperature", Convert: tenth, NeededValues: 1},
		31: &TagDefinition{TagName: "zone-b/water-max-temperature", Convert: tenth, NeededValues: 1},
		32: &TagDefinition{TagName: "zone-b/calculated-temperature", Convert: tenth, NeededValues: 1},
		33: &TagDefinition{TagName: "zone-b/water-temperature", Convert: tenth, NeededValues: 1},
		35: &TagDefinition{TagName: "zone-c/day-target-temperature", Convert: tenth, NeededValues: 1},
		36: &TagDefinition{TagName: "zone-c/night-target-temperature", Convert: tenth, NeededValues: 1},
		37: &TagDefinition{TagName: "zone-c/antifreeze-target-temperature", Convert: tenth, NeededValues: 1},
		38: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "zone-c/mode", Convert: derogBitEnglish},
				{TagName: "zone-c/mode-raw", Convert: unit},
				{TagName: "zone-c/mode-simple", Convert: derogBitSimpleEnglish},
			},
			NeededValues: 1,
		},
		39:  &TagDefinition{TagName: "zone-c/temperature", Convert: tenth, NeededValues: 1},
		40:  &TagDefinition{TagName: "zone-c/sensor-influence", Convert: unit, NeededValues: 1},
		41:  &TagDefinition{TagName: "zone-c/curve", Convert: tenth, NeededValues: 1},
		42:  &TagDefinition{TagName: "zone-c/water-min-temperature", Convert: tenth, NeededValues: 1},
		43:  &TagDefinition{TagName: "zone-c/water-max-temperature", Convert: tenth, NeededValues: 1},
		44:  &TagDefinition{TagName: "zone-c/calculated-temperature", Convert: tenth, NeededValues: 1},
		45:  &TagDefinition{TagName: "zone-c/water-temperature", Convert: tenth, NeededValues: 1},
		59:  &TagDefinition{TagName: "dhw/target-temperature", Convert: tenth, NeededValues: 1},
		60:  &TagDefinition{TagName: "dhw/priority", Convert: unit, NeededValues: 1},
		61:  &TagDefinition{TagName: "dhw/pump-postrun", Convert: unit, NeededValues: 1},
		62:  &TagDefinition{TagName: "dhw/temperature", Convert: tenth, NeededValues: 1},
		64:  &TagDefinition{TagName: "boiler/leading-boiler", Convert: unit, NeededValues: 1},
		68:  &TagDefinition{TagName: "boiler/day-curve-footprint", Convert: tenth, NeededValues: 1},
		69:  &TagDefinition{TagName: "boiler/night-curve-footprint", Convert: tenth, NeededValues: 1},
		70:  &TagDefinition{TagName: "boiler/min-temperature", Convert: tenth, NeededValues: 1},
		71:  &TagDefinition{TagName: "boiler/max-temperature", Convert: tenth, NeededValues: 1},
		72:  &TagDefinition{TagName: "boiler/diff-a", Convert: tenth, NeededValues: 1},
		73:  &TagDefinition{TagName: "boiler/diff-b", Convert: tenth, NeededValues: 1},
		74:  &TagDefinition{TagName: "boiler/calculated-temperature", Convert: tenth, NeededValues: 1},
		75:  &TagDefinition{TagName: "boiler/temperature", Convert: tenth, NeededValues: 1},
		76:  &TagDefinition{TagName: "boiler/smoke-temp", Convert: unit, NeededValues: 1},
		77:  &TagDefinition{TagName: "boiler/start-count-tenth", Convert: unit, NeededValues: 1},
		78:  &TagDefinition{TagName: "boiler/hours-count-tenth", Convert: unit, NeededValues: 1},
		89:  &TagDefinition{TagName: "boiler/base-ecs", Convert: baseEcs, NeededValues: 1},
		96:  &TagDefinition{TagName: "dhw/night-target-temperature", Convert: tenth, NeededValues: 1},
		102: &TagDefinition{TagName: "outside/mean-temperature", Convert: tenth, NeededValues: 1},
		108: &TagDefinition{TagName: "boiler/date", Convert: dayMonthYear, NeededValues: 3},
		113: &TagDefinition{TagName: "boiler/smoke-temp-inst", Convert: unit, NeededValues: 1},
		117: &TagDefinition{TagName: "boiler/temperature", Convert: tenth, NeededValues: 1},
		121: &TagDefinition{TagName: "dhw/target-temperature", Convert: tenth, NeededValues: 1},
		126: &TagDefinition{TagName: "zone-a/schedule-p4", Convert: jsonWeekSchedule, NeededValues: 21},
		147: &TagDefinition{TagName: "zone-b/schedule-p4", Convert: jsonWeekSchedule, NeededValues: 21},
		168: &TagDefinition{TagName: "zone-c/schedule-p4", Convert: jsonWeekSchedule, NeededValues: 21},
		189: &TagDefinition{TagName: "dhw/schedule", Convert: jsonWeekSchedule, NeededValues: 21},
		210: &TagDefinition{TagName: "zone-aux/schedule", Convert: jsonWeekSchedule, NeededValues: 21},
		231: &TagDefinition{TagName: "zone-a/program", Convert: unit, NeededValues: 1},
		232: &TagDefinition{TagName: "zone-b/program", Convert: unit, NeededValues: 1},
		233: &TagDefinition{TagName: "zone-c/program", Convert: unit, NeededValues: 1},
		247: &TagDefinition{TagName: "zone-a/autoadapt-shift", Convert: tenth, NeededValues: 1},
		248: &TagDefinition{TagName: "zone-b/autoadapt-shift", Convert: tenth, NeededValues: 1},
		249: &TagDefinition{TagName: "zone-c/autoadapt-shift", Convert: tenth, NeededValues: 1},
		251: &TagDefinition{TagName: "boiler/start-count-unit", Convert: unit, NeededValues: 1},
		252: &TagDefinition{TagName: "boiler/hours-count-unit", Convert: unit, NeededValues: 1},
		263: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "boiler/language", Convert: languageEnglish},
				{TagName: "boiler/language-raw", Convert: unit},
			},
			NeededValues: 1,
		},
		264: &TagDefinition{TagName: "boiler/building-inertia", Convert: unit, NeededValues: 1},
		266: &TagDefinition{TagName: "boiler/bandwidth", Convert: tenth, NeededValues: 1},
		267: &TagDefinition{TagName: "boiler/3WV-shift", Convert: tenth, NeededValues: 1},
		269: &TagDefinition{TagName: "boiler/minimum-runing-time", Convert: unit, NeededValues: 1},
		271: &TagDefinition{TagName: "boiler/burner-temporisation", Convert: unit, NeededValues: 1},
		272: &TagDefinition{TagName: "boiler/pump-postrun", Convert: unit, NeededValues: 1},
		274: &TagDefinition{TagName: "outside/calibration", Convert: tenth, NeededValues: 1},
		275: &TagDefinition{TagName: "zone-a/calibration", Convert: tenth, NeededValues: 1},
		276: &TagDefinition{TagName: "zone-b/calibration", Convert: tenth, NeededValues: 1},
		277: &TagDefinition{TagName: "zone-c/calibration", Convert: tenth, NeededValues: 1},
		282: &TagDefinition{TagName: "zone-a/anticipation", Convert: anticipation, NeededValues: 1},
		283: &TagDefinition{TagName: "zone-b/anticipation", Convert: anticipation, NeededValues: 1},
		284: &TagDefinition{TagName: "zone-c/anticipation", Convert: anticipation, NeededValues: 1},
		289: &TagDefinition{TagName: "zone-a/day-curve-footprint", Convert: footprint, NeededValues: 1},
		290: &TagDefinition{TagName: "zone-a/night-curve-footprint", Convert: footprint, NeededValues: 1},
		291: &TagDefinition{TagName: "zone-b/day-curve-footprint", Convert: footprint, NeededValues: 1},
		292: &TagDefinition{TagName: "zone-b/night-curve-footprint", Convert: footprint, NeededValues: 1},
		296: &TagDefinition{TagName: "zone-a/zone-type", Convert: zoneATypeEnglish, NeededValues: 1},
		297: &TagDefinition{TagName: "zone-b/zone-type", Convert: zoneBCTypeEnglish, NeededValues: 1},
		298: &TagDefinition{TagName: "zone-a/water-min-temperature", Convert: tenth, NeededValues: 1},
		299: &TagDefinition{TagName: "zone-a/water-max-temperature", Convert: tenth, NeededValues: 1},
		305: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "boiler/maximum-fan-speed", Convert: fan},
				{TagName: "boiler/maximum-fan-raw", Convert: unit},
			},
			NeededValues: 1,
		},
		307: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "boiler/fan-speed", Convert: fan},
				{TagName: "boiler/fan-raw", Convert: unit},
			},
			NeededValues: 1,
		},
		309: &TagDefinition{TagName: "schedule/day-begin-1", Convert: dayMonth, NeededValues: 2},
		311: &TagDefinition{TagName: "schedule/day-end-1", Convert: dayMonth, NeededValues: 2},
		313: &TagDefinition{TagName: "schedule/day-begin-2", Convert: dayMonth, NeededValues: 2},
		315: &TagDefinition{TagName: "schedule/day-end-2", Convert: dayMonth, NeededValues: 2},
		317: &TagDefinition{TagName: "schedule/day-begin-3", Convert: dayMonth, NeededValues: 2},
		319: &TagDefinition{TagName: "schedule/day-end-3", Convert: dayMonth, NeededValues: 2},
		321: &TagDefinition{TagName: "schedule/day-begin-4", Convert: dayMonth, NeededValues: 2},
		323: &TagDefinition{TagName: "schedule/day-end-4", Convert: dayMonth, NeededValues: 2},
		325: &TagDefinition{TagName: "schedule/day-begin-5", Convert: dayMonth, NeededValues: 2},
		327: &TagDefinition{TagName: "schedule/day-end-5", Convert: dayMonth, NeededValues: 2},
		329: &TagDefinition{TagName: "schedule/day-begin-6", Convert: dayMonth, NeededValues: 2},
		331: &TagDefinition{TagName: "schedule/day-end-6", Convert: dayMonth, NeededValues: 2},
		333: &TagDefinition{TagName: "schedule/day-begin-7", Convert: dayMonth, NeededValues: 2},
		335: &TagDefinition{TagName: "schedule/day-end-7", Convert: dayMonth, NeededValues: 2},
		337: &TagDefinition{TagName: "schedule/day-begin-8", Convert: dayMonth, NeededValues: 2},
		339: &TagDefinition{TagName: "schedule/day-end-8", Convert: dayMonth, NeededValues: 2},
		341: &TagDefinition{TagName: "schedule/day-begin-9", Convert: dayMonth, NeededValues: 2},
		343: &TagDefinition{TagName: "schedule/day-end-9", Convert: dayMonth, NeededValues: 2},
		345: &TagDefinition{TagName: "schedule/day-begin-10", Convert: dayMonth, NeededValues: 2},
		347: &TagDefinition{TagName: "schedule/day-end-10", Convert: dayMonth, NeededValues: 2},
		358: &TagDefinition{TagName: "zone-c/day-curve-footprint", Convert: tenth, NeededValues: 1},
		359: &TagDefinition{TagName: "zone-c/night-curve-footprint", Convert: tenth, NeededValues: 1},
		360: &TagDefinition{TagName: "zone-c/zone-type", Convert: zoneBCTypeEnglish, NeededValues: 1},
		426: &TagDefinition{TagName: "boiler/boiler-3WV-temperature-shift", Convert: tenth, NeededValues: 1},
		436: &TagDefinition{TagName: "boiler/calculated-setpoint", Convert: tenth, NeededValues: 1},
		437: &TagDefinition{TagName: "boiler/pressure", Convert: tenth, NeededValues: 1},
		438: &TagDefinition{TagName: "boiler/3wv-bandwidth", Convert: tenth, NeededValues: 1},
		451: &TagDefinition{TagName: "boiler/ionization-current", Convert: tenth, NeededValues: 1},
		452: &TagDefinition{TagName: "boiler/temperature", Convert: tenth, NeededValues: 1},
		453: &TagDefinition{TagName: "boiler/return-temperature", Convert: tenth, NeededValues: 1},
		454: &TagDefinition{TagName: "boiler/smoke-temperature", Convert: tenth, NeededValues: 1},
		455: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "boiler/fan-speed", Convert: fan},
				{TagName: "boiler/fan-raw", Convert: unit},
			},
			NeededValues: 1,
		},
		456: &TagDefinition{TagName: "boiler/pressure", Convert: tenth, NeededValues: 1},
		457: &TagDefinition{TagName: "boiler/type", Convert: unit, NeededValues: 1},
		459: &TagDefinition{TagName: "dhw/temperature", Convert: tenth, NeededValues: 1},
		462: &TagDefinition{TagName: "boiler/calculated-temperature", Convert: tenth, NeededValues: 1},
		465: &TagDefinition{TagName: "boiler/error-code", Convert: errorCode, NeededValues: 1},
		471: &TagDefinition{TagName: "boiler/power-inst", Convert: tenth, NeededValues: 1},
		472: &TagDefinition{TagName: "boiler/power-average", Convert: tenth, NeededValues: 1},
		473: &TagDefinition{TagName: "boiler/modulated-power", Convert: unit, NeededValues: 1},
		474: &TagDefinition{TagName: "boiler/output-state", Convert: outputState, NeededValues: 2},
		480: &TagDefinition{TagName: "boiler/screen-text", Convert: texte14, NeededValues: 7},
		507: &TagDefinition{TagName: "boiler/start-count", Convert: unitAndTen, NeededValues: 2},
		509: &TagDefinition{TagName: "boiler/hours-count", Convert: unitAndTen, NeededValues: 2},
		600: &TagDefinition{TagName: "boiler/version", Convert: unit, NeededValues: 1},
		601: &TagDefinition{TagName: "outside/temperature", Convert: tenth, NeededValues: 1},
		602: &TagDefinition{TagName: "boiler/temperature", Convert: tenth, NeededValues: 1},
		603: &TagDefinition{TagName: "dhw/temperature", Convert: tenth, NeededValues: 1},
		604: &TagDefinition{TagName: "boiler/smoke-temperature", Convert: tenth, NeededValues: 1},
		605: &TagDefinition{TagName: "zone-b/water-temperature", Convert: tenth, NeededValues: 1},
		606: &TagDefinition{TagName: "zone-c/water-temperature", Convert: tenth, NeededValues: 1},
		607: &TagDefinition{TagName: "boiler/return-temperature", Convert: tenth, NeededValues: 1},
		608: &TagDefinition{TagName: "boiler/ionization-current", Convert: tenth, NeededValues: 1},
		609: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "boiler/fan-speed", Convert: fan},
				{TagName: "boiler/fan-raw", Convert: unit},
			},
			NeededValues: 1,
		},
		610: &TagDefinition{TagName: "boiler/pressure", Convert: tenth, NeededValues: 1},
		614: &TagDefinition{TagName: "zone-a/temperature", Convert: tenth, NeededValues: 1},
		615: &TagDefinition{TagName: "zone-a/calculated-temperature", Convert: tenth, NeededValues: 1},
		616: &TagDefinition{TagName: "zone-b/temperature", Convert: tenth, NeededValues: 1},
		617: &TagDefinition{TagName: "zone-b/calculated-temperature", Convert: tenth, NeededValues: 1},
		618: &TagDefinition{TagName: "zone-c/temperature", Convert: tenth, NeededValues: 1},
		619: &TagDefinition{TagName: "zone-c/calculated-temperature", Convert: tenth, NeededValues: 1},
		620: &TagDefinition{TagName: "boiler/calculated-temperature", Convert: tenth, NeededValues: 1},
		622: &TagDefinition{TagName: "boiler/aux1-temperature", Convert: tenth, NeededValues: 1},
		623: &TagDefinition{TagName: "boiler/aux2-temperature", Convert: tenth, NeededValues: 1},
		624: &TagDefinition{TagName: "boiler/e-univ-temperature", Convert: tenth, NeededValues: 1},
		625: &TagDefinition{TagName: "boiler/exchange-temperature", Convert: tenth, NeededValues: 1},
		629: &TagDefinition{TagName: "boiler/average-flow-sensor-temperature", Convert: tenth, NeededValues: 1},
		634: &TagDefinition{TagName: "boiler/ten-volts-voltage-input", Convert: tenth, NeededValues: 1},
		637: &TagDefinition{TagName: "zone-a/active-mode", Convert: activeModeEnglish, NeededValues: 1},
		638: &TagDefinition{TagName: "zone-b/active-mode", Convert: activeModeEnglish, NeededValues: 1},
		639: &TagDefinition{TagName: "zone-c/active-mode", Convert: activeModeEnglish, NeededValues: 1},
		640: &TagDefinition{TagName: "dhw/active-mode", Convert: activeModeEnglish, NeededValues: 1},
		641: &TagDefinition{TagName: "zone-aux/active-mode", Convert: activeModeEnglish, NeededValues: 1},
		644: &TagDefinition{TagName: "boiler/active-mode", Convert: boilerModeEnglish, NeededValues: 1},
		650: &TagDefinition{TagName: "zone-a/day-target-temperature", Convert: tenth, NeededValues: 1},
		651: &TagDefinition{TagName: "zone-a/night-target-temperature", Convert: tenth, NeededValues: 1},
		652: &TagDefinition{TagName: "zone-a/antifreeze-target-temperature", Convert: tenth, NeededValues: 1},
		653: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "zone-a/mode", Convert: derogBitEnglish},
				{TagName: "zone-a/mode-raw", Convert: unit},
				{TagName: "zone-a/mode-simple", Convert: derogBitSimpleEnglish},
			},
			NeededValues: 1,
		},
		654: &TagDefinition{TagName: "zone-a/sensor-influence", Convert: unit, NeededValues: 1},
		655: &TagDefinition{TagName: "zone-a/curve", Convert: tenth, NeededValues: 1},
		656: &TagDefinition{TagName: "zone-b/day-target-temperature", Convert: tenth, NeededValues: 1},
		657: &TagDefinition{TagName: "zone-b/night-target-temperature", Convert: tenth, NeededValues: 1},
		658: &TagDefinition{TagName: "zone-b/antifreeze-target-temperature", Convert: tenth, NeededValues: 1},
		659: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "zone-b/mode", Convert: derogBitEnglish},
				{TagName: "zone-b/mode-raw", Convert: unit},
				{TagName: "zone-b/mode-simple", Convert: derogBitSimpleEnglish},
			},
			NeededValues: 1,
		},
		660: &TagDefinition{TagName: "zone-b/sensor-influence", Convert: unit, NeededValues: 1},
		661: &TagDefinition{TagName: "zone-b/curve", Convert: tenth, NeededValues: 1},
		662: &TagDefinition{TagName: "zone-b/water-min-temperature", Convert: tenth, NeededValues: 1},
		663: &TagDefinition{TagName: "zone-b/water-max-temperature", Convert: tenth, NeededValues: 1},
		664: &TagDefinition{TagName: "zone-c/day-target-temperature", Convert: tenth, NeededValues: 1},
		665: &TagDefinition{TagName: "zone-c/night-target-temperature", Convert: tenth, NeededValues: 1},
		666: &TagDefinition{TagName: "zone-c/antifreeze-target-temperature", Convert: tenth, NeededValues: 1},
		667: &MultipleTagDefinition{
			Definitions: []struct {
				TagName string
				Convert func(rawTable []uint16) interface{}
			}{
				{TagName: "zone-c/mode", Convert: derogBitEnglish},
				{TagName: "zone-c/mode-raw", Convert: unit},
				{TagName: "zone-c/mode-simple", Convert: derogBitSimpleEnglish},
			},
			NeededValues: 1,
		},
		668: &TagDefinition{TagName: "zone-c/sensor-influence", Convert: unit, NeededValues: 1},
		669: &TagDefinition{TagName: "zone-c/curve", Convert: tenth, NeededValues: 1},
		670: &TagDefinition{TagName: "zone-c/water-min-temperature", Convert: tenth, NeededValues: 1},
		671: &TagDefinition{TagName: "zone-c/water-max-temperature", Convert: tenth, NeededValues: 1},
		672: &TagDefinition{TagName: "dhw/day-target-temperature", Convert: tenth, NeededValues: 1},
		673: &TagDefinition{TagName: "dhw/night-target-temperature", Convert: tenth, NeededValues: 1},
		674: &TagDefinition{TagName: "dhw/priority", Convert: unit, NeededValues: 1},
		677: &TagDefinition{TagName: "boiler/min-temperature", Convert: tenth, NeededValues: 1},
		678: &TagDefinition{TagName: "boiler/max-temperature", Convert: tenth, NeededValues: 1},
		679: &TagDefinition{TagName: "boiler/hours-minute", Convert: hoursMinutes, NeededValues: 2},
		681: &TagDefinition{TagName: "boiler/dayofweek", Convert: unit, NeededValues: 1},
		682: &TagDefinition{TagName: "boiler/date", Convert: dayMonthYear, NeededValues: 3},
		686: &TagDefinition{TagName: "zone-b/swimming-pool-target-temperature", Convert: tenth, NeededValues: 1},
		687: &TagDefinition{TagName: "zone-c/swimming-pool-target-temperature", Convert: tenth, NeededValues: 1},
		707: &TagDefinition{TagName: "boiler/hp-state-bits", Convert: hpStateBitEnglish, NeededValues: 1},
		708: &TagDefinition{TagName: "boiler/hp-state", Convert: hpStateEnglish, NeededValues: 1},
		710: &TagDefinition{TagName: "boiler/pcu-state", Convert: unit, NeededValues: 1},
		711: &TagDefinition{TagName: "boiler/pcu-substate", Convert: unit, NeededValues: 1},
		712: &TagDefinition{TagName: "boiler/pcu-block", Convert: unit, NeededValues: 1},
		713: &TagDefinition{TagName: "boiler/pcu-lock", Convert: unit, NeededValues: 1},
		721: &TagDefinition{TagName: "zone-a/antifreeze-duration", Convert: unit, NeededValues: 1},
		724: &TagDefinition{TagName: "zone-b/antifreeze-duration", Convert: unit, NeededValues: 1},
		727: &TagDefinition{TagName: "zone-c/antifreeze-duration", Convert: unit, NeededValues: 1},
		734: &TagDefinition{TagName: "boiler/second-calculated-temperature", Convert: tenth, NeededValues: 1},
		735: &TagDefinition{TagName: "boiler/state", Convert: boilerStateBitEnglish, NeededValues: 1},
		741: &TagDefinition{TagName: "boiler/system-input-state", Convert: systemInputStateEnglish, NeededValues: 1},
		744: &TagDefinition{TagName: "zone-aux/type", Convert: zoneAuxTypeEnglish, NeededValues: 1},
		770: &TagDefinition{TagName: "boiler/hours-minute", Convert: hoursMinutes, NeededValues: 2},
		772: &TagDefinition{TagName: "boiler/dayofweek", Convert: unit, NeededValues: 1},
		773: &TagDefinition{TagName: "boiler/date", Convert: dayMonthYear, NeededValues: 3},
		788: &TagDefinition{TagName: "boiler/heating-power", Convert: power, NeededValues: 3},
		791: &TagDefinition{TagName: "boiler/dhw-power", Convert: power, NeededValues: 3},
		794: &TagDefinition{TagName: "boiler/cooling-power", Convert: power, NeededValues: 3},
	}

	WriteTable = map[string]*WriteTagDefinition{
		"zone-a/program/SET":                  {Address: 231, Convert: writeUnit},
		"zone-a/mode-simple/SET":              {Address: 653, Convert: writeDerogBitSimple},
		"zone-a/mode-raw/SET":                 {Address: 653, Convert: writeUnit},
		"zone-a/antifreeze-duration/SET":      {Address: 721, Convert: writeUnit},
		"zone-a/day-target-temperature/SET":   {Address: 650, Convert: writeTenth},
		"zone-a/night-target-temperature/SET": {Address: 651, Convert: writeTenth},

		"zone-b/program/SET":                  {Address: 232, Convert: writeUnit},
		"zone-b/mode-simple/SET":              {Address: 659, Convert: writeDerogBitSimple},
		"zone-b/mode-raw/SET":                 {Address: 659, Convert: writeUnit},
		"zone-b/antifreeze-duration/SET":      {Address: 724, Convert: writeUnit},
		"zone-b/day-target-temperature/SET":   {Address: 656, Convert: writeTenth},
		"zone-b/night-target-temperature/SET": {Address: 657, Convert: writeTenth},
	}
}
