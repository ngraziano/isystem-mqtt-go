package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

const (
	baseecsAuxPump         = 1
	baseecsZoneAPumpBoiler = 1 << 1
	baseecsBurner1_2       = 1 << 2
	baseecsBurner1_1       = 1 << 3
	baseecsZoneAPump       = 1 << 4
	baseecsDhwPump         = 1 << 5
	baseecsAlarmBurner     = 1 << 6
	baseecsValve           = 1 << 8
)

// ScheduleEntry represents a single period in a day's schedule.
type ScheduleEntry struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	return fmt.Sprintf("%02d:%02d", h, m)
}

// daySchedule converts 3 words into a schedule for a single day.
func daySchedule(rawTable []uint16) []ScheduleEntry {
	var schedule []ScheduleEntry
	currentMode := 0
	var startTime time.Duration
	currentTime := time.Duration(0)
	intervalForBit := 30 * time.Minute

	for _, word := range rawTable {
		for i := 0; i < 16; i++ {
			mode := int(word & 0x8000)
			word <<= 1

			if mode == 0 && currentMode != 0 {
				schedule = append(schedule, ScheduleEntry{Start: formatDuration(startTime), End: formatDuration(currentTime)})
			}

			currentTime += intervalForBit

			if mode == 0 {
				startTime = currentTime
			}
			currentMode = mode
		}
	}
	if currentMode != 0 {
		schedule = append(schedule, ScheduleEntry{Start: formatDuration(startTime), End: formatDuration(currentTime)})
	}
	return schedule
}

// languageEnglish converts a language code to its English name.
func languageEnglish(rawTable []uint16) interface{} {
	switch rawTable[0] {
	case 0:
		return "French"
	case 1:
		return "German"
	case 2:
		return "English"
	case 3:
		return "Italian"
	case 4:
		return "Spanish"
	case 5:
		return "Dutch"
	case 6:
		return "Polish"
	case 7:
		return "Turkish"
	case 8:
		return "Russian"
	default:
		return "Unknown"
	}
}

var languageNameToValue = map[string]uint16{
	"French":  0,
	"German":  1,
	"English": 2,
	"Italian": 3,
	"Spanish": 4,
	"Dutch":   5,
	"Polish":  6,
	"Turkish": 7,
	"Russian": 8,
}

// writeLanguage converts an English language name to its code.
func writeLanguage(value string) []uint16 {
	if code, ok := languageNameToValue[value]; ok {
		return []uint16{code}
	}
	return nil
}

var derogNameToValue = map[string]uint16{
	"Vacances":    bitAntifreeze | bitEndOfProgram,
	"Nuit":        bitNight | bitEndOfProgram,
	"Jour":        bitDay | bitEndOfProgram,
	"Automatique": bitAuto,
	"Vacation":    bitAntifreeze | bitEndOfProgram,
	"Night":       bitNight | bitEndOfProgram,
	"Day":         bitDay | bitEndOfProgram,
	"Automatic":   bitAuto,
}

// zoneATypeEnglish converts zone A type code to string.
func zoneATypeEnglish(rawTable []uint16) interface{} {
	switch rawTable[0] {
	case 0:
		return "Disable"
	case 1:
		return "Direct"
	case 5:
		return "Program"
	case 7:
		return "H.temp"
	case 11:
		return "DHW"
	case 15:
		return "Electrical DHW"
	default:
		return "Unknown"
	}
}

// zoneBCTypeEnglish converts zone B/C type code to string.
func zoneBCTypeEnglish(rawTable []uint16) interface{} {
	switch rawTable[0] {
	case 1:
		return "Direct"
	case 2:
		return "3WV"
	case 4:
		return "swiming pool"
	default:
		return "NA"
	}
}

const (
	output1Burner              = 3
	output1HydraulicValveOpen  = 1 << 2
	output1HydraulicValveClose = 1 << 3
	output1BoilerPump          = 1 << 4
	output1Unknown1            = 1 << 5

	output2DhwPump       = 1 << 0
	output2ZoneAPump     = 1 << 1
	output2ZoneBPump     = 1 << 4
	output2ZoneB3WvOpen  = 1 << 5
	output2ZoneB3WvClose = 1 << 6
	output2ZoneCPump     = 1 << 7
	output2ZoneC3WvOpen  = 1 << 8
	output2ZoneC3WvClose = 1 << 9
	output2AuxPump       = 1 << 10
)

// outputState converts output state to JSON.
func outputState(rawTable []uint16) interface{} {
	if len(rawTable) < 2 {
		return "{}"
	}
	result := make(map[string]interface{})
	val1 := rawTable[0]
	result["burner"] = val1 & output1Burner
	result["hydraulic_valve_open"] = val1&output1HydraulicValveOpen != 0
	result["hydraulic_valve_close"] = val1&output1HydraulicValveClose != 0
	result["hydraulic_boiler_pump"] = val1&output1BoilerPump != 0
	result["UNKNOWN1"] = val1&output1Unknown1 != 0

	val2 := rawTable[1]
	result["DHW_pump"] = val2&output2DhwPump != 0
	result["zone_A_pump"] = val2&output2ZoneAPump != 0
	result["zone_B_pump"] = val2&output2ZoneBPump != 0
	result["zone_B_3WV_open"] = val2&output2ZoneB3WvOpen != 0
	result["zone_B_3WV_close"] = val2&output2ZoneB3WvClose != 0
	result["zone_C_pump"] = val2&output2ZoneCPump != 0
	result["zone_C_3WV_open"] = val2&output2ZoneC3WvOpen != 0
	result["zone_C_3Wv_close"] = val2&output2ZoneC3WvClose != 0
	result["AUX_pump"] = val2&output2AuxPump != 0

	jsonResult, err := json.Marshal(result)
	if err != nil {
		return "{}"
	}
	return string(jsonResult)
}

// boilerModeEnglish converts boiler mode code to English string.
func boilerModeEnglish(rawTable []uint16) interface{} {
	switch rawTable[0] {
	case 4:
		return "Summer"
	case 5:
		return "Winter"
	default:
		return "Unknown"
	}
}

// hpStateEnglish converts HP state code to English string.
func hpStateEnglish(rawTable []uint16) interface{} {
	switch rawTable[0] {
	case 0:
		return "Stop"
	case 1:
		return "Heating mode"
	case 2:
		return "Heating mode+comp"
	case 4:
		return "Cooling mode"
	case 5:
		return "Cooling mode+comp on"
	default:
		return "Unknown"
	}
}

// hpStateBitEnglish converts HP state bit flags to English string.
func hpStateBitEnglish(rawTable []uint16) interface{} {
	value := rawTable[0]
	var s strings.Builder
	if value&(1<<1) != 0 {
		s.WriteString("[Defrosting] ")
	}
	// The Python code has multiple (1 << 1) which is likely a copy-paste error.
	// Assuming it meant different bits. For now, replicating as is.
	if value&(1<<1) != 0 {
		s.WriteString("[Boiler Pump Backup] ")
	}
	if value&(1<<1) != 0 {
		s.WriteString("[Boiler Backup] ")
	}
	if value&(1<<1) != 0 {
		s.WriteString("[HP Pump] ")
	}
	if value&(1<<1) != 0 {
		s.WriteString("[Backup 2] ")
	}
	if value&(1<<1) != 0 {
		s.WriteString("[Backup 1] ")
	}
	if value&(1<<1) != 0 {
		s.WriteString("[Compressor] ")
	}
	return strings.TrimSpace(s.String())
}

// systemInputStateEnglish converts system input state code to English string.
func systemInputStateEnglish(rawTable []uint16) interface{} {
	switch rawTable[0] {
	case 0:
		return "Disable"
	case 1:
		return "System"
	case 2:
		return "Storage tank"
	case 3:
		return "DHW STRAT"
	case 4:
		return "Storage tank+ DHW"
	default:
		return "Unknown"
	}
}

// zoneAuxTypeEnglish converts zone aux type code to English string.
func zoneAuxTypeEnglish(rawTable []uint16) interface{} {
	switch rawTable[0] {
	case 0, 1, 2, 4:
		return "NA"
	case 3:
		return "DHW loop"
	case 5:
		return "Program"
	case 8:
		return "primary pump"
	case 9:
		return "burner command"
	case 11:
		return "DHW"
	case 13:
		return "failure"
	case 15:
		return "Electrical DHW"
	case 17:
		return "VM pump"
	case 18:
		return "cascade failure"
	default:
		return "Unknown"
	}
}

// boilerStateBitEnglish converts boiler state bit flags to English string.
func boilerStateBitEnglish(rawTable []uint16) interface{} {
	value := rawTable[0]
	var s strings.Builder
	if value&(1<<1) != 0 {
		s.WriteString("[Direct Circuit OFF] ")
	}
	if value&(1<<2) != 0 {
		s.WriteString("[3WV Circuit OFF] ")
	}
	if value&(1<<3) != 0 {
		s.WriteString("[Secondary pump] ")
	}
	if value&(1<<15) != 0 {
		s.WriteString("[Cascade faliure] ")
	}
	return strings.TrimSpace(s.String())
}

// activeModeEnglish converts active mode code to English string.
func activeModeEnglish(rawTable []uint16) interface{} {
	switch rawTable[0] {
	case 0:
		return "Vacation"
	case 2:
		return "Night"
	case 4:
		return "Day"
	default:
		return "Unknown"
	}
}

// errorCode converts an error code to a human-readable string.
func errorCode(rawTable []uint16) interface{} {
	value := rawTable[0]
	switch value {
	case 0x0000:
		return "D3:OUTL S.B FAIL."
	case 0x0001:
		return "D4:OUTL S.C FAIL."
	case 0x0002:
		return "D5:OUTSI.S.FAIL."
	case 0x0003:
		return "D7:SYST.SENS.FAIL."
	case 0x0004:
		return "D9:DHW S.FAILURE"
	case 0x0005:
		return "D11:ROOM S.A FAIL."
	case 0x0006:
		return "D12:ROOM S.B FAIL."
	case 0x0007:
		return "D13:ROOM S.C FAIL."
	case 0x0008:
		return "D14:MC COM.FAIL"
	case 0x0009:
		return "D15:ST.TANK S.FAIL"
	case 0x000A:
		return "D16:SWIM.P.B.S.FA"
	case 0x000B:
		return "D16:SWIM.P.C.S.FA"
	case 0x000C:
		return "D17:DHW 2 S.FAIL"
	case 0x000D:
		return "D27:PCU COM.FAIL"
	case 0x000E:
		return "Not Available"
	case 0x000F:
		return "Not Available"
	case 0x0010:
		return "Not Available"
	case 0x0011:
		return "Not Available"
	case 0x0012:
		return "D32:5 RESET:ON/OFF"
	case 0x0013:
		return "D37:TA-S SHORT-CIR"
	case 0x0014:
		return "D38:TA-S DISCONNEC"
	case 0x0015:
		return "D39:TA-S FAILURE"
	case 0x0016:
		return "D50:OTH COM.FAIL"
	case 0x0017:
		return "D51:DEF :SEE BOILER"
	case 0x0018:
		return "D18:SOL.HW S.FAIL"
	case 0x0019:
		return "D19:SOL.COL.S.FAIL"
	case 0x001A:
		return "D20:SOL COM.FAIL"
	case 0x001B:
		return "D99:DEF.BAD PCU"
	case 0x001C:
		return "D40:FAIL UNKNOWN"
	case 0x001D:
		return "D254:FAIL UNKNOWN"
	case 0x0800:
		return "B0:PSU FAIL"
	case 0x0801:
		return "B1:PSU PARAM FAIL"
	case 0x0802:
		return "B2:EXCHAN.S.FAIL"
	case 0x0803:
		return "B3:EXCHAN.S.FAIL"
	case 0x0804:
		return "B4:EXCHAN.S.FAIL"
	case 0x0805:
		return "B5:STB EXCHANGE"
	case 0x0806:
		return "B6:BACK S.FAILURE"
	case 0x0807:
		return "B7:BACK S.FAILURE"
	case 0x0808:
		return "B8:BACK S.FAILURE"
	case 0x0809:
		return "B9:STB BACK"
	case 0x080A:
		return "B10:DT.EXCH.BAC.FAIL"
	case 0x080B:
		return "B11:DT.BAC.EXCH.FAIL"
	case 0x080C:
		return "B12:STB OPEN"
	case 0x080D:
		return "B14:BURNER FAILURE"
	case 0x080E:
		return "B15:CCE.TST.FAIL"
	case 0x080F:
		return "B16:PARASIT FLAME"
	case 0x0810:
		return "B17:VALVE FAIL"
	case 0x0811:
		return "B32:DEF.OUTLET S."
	case 0x0812:
		return "B33:DEF.OUTLET S."
	case 0x0813:
		return "B34:FAN FAILURE"
	case 0x0814:
		return "B35:BACK>BOIL FAIL"
	case 0x0815:
		return "B36:I-CURRENT FAIL"
	case 0x0816:
		return "B37:SU COM.FAIL"
	case 0x0817:
		return "B38:PCU COM.FAIL"
	case 0x0818:
		return "B39:BL OPEN FAIL"
	case 0x0819:
		return "B255:FAIL UNKNOWN"
	case 0x081A:
		return "B254:FAIL UNKNOWN"
	case 0x1000:
		return "DEF.PSU 00"
	case 0x1001:
		return "DEF.PSU PARAM 01"
	case 0x1002:
		return "DEF.S.DEPART 02"
	case 0x1003:
		return "DEF.S.DEPART 03"
	case 0x1004:
		return "DEF.S.DEPART 04"
	case 0x1005:
		return "STB DEPART 05"
	case 0x1006:
		return "DEF.S.RETOUR 06"
	case 0x1007:
		return "DEF.S.RETOUR 07"
	case 0x1008:
		return "DEF.S.RETOUR 08"
	case 0x1009:
		return "STB RETOUR 09"
	case 0x100A:
		return "DT.DEP-RET<MIN 10"
	case 0x100B:
		return "DT.DEP-RET>MAX 11"
	case 0x100C:
		return "STB OUVERT 12"
	case 0x100D:
		return "DEF.ALLUMAGE 14"
	case 0x100E:
		return "FLAM.PARASI. 16"
	case 0x100F:
		return "DEF.VANNE GAZ 17"
	case 0x1010:
		return "DEF.VENTILO 34"
	case 0x1011:
		return "DEF.RET>CHAUD 35"
	case 0x1012:
		return "DEF.IONISATION 36"
	case 0x1013:
		return "DEF.COM.SU 37"
	case 0x1014:
		return "DEF.COM PCU 38"
	case 0x1015:
		return "DEF BL OUVERT 39"
	case 0x1016:
		return "DEF.TEST.HRU 40"
	case 0x1017:
		return "DEF.MANQUE EAU 250"
	case 0x1018:
		return "DEF.MANOMETRE 251"
	case 0x1019:
		return "DEF.INCONNU 255"
	case 0x101A:
		return "DEF.INCONNU 254"
	case 0x1800:
		return "L0:PSU FAIL"
	case 0x1801:
		return "L1:PSU PARAM FAIL"
	case 0x1802:
		return "L2:STB OUTLET"
	case 0x1803:
		return "L3:DEF.OIL.SENSOR"
	case 0x1804:
		return "L4:BURNER FAILURE"
	case 0x1805:
		return "L5:DEF.INTERNAL"
	case 0x1806:
		return "L6:DEF.SPEED.MOT"
	case 0x1807:
		return "L7:DEF.T.WARM UP"
	case 0x1808:
		return "L8:DEF.PAR.FLAME"
	case 0x1809:
		return "L9:OIL.PRES FAIL."
	case 0x180A:
		return "L30:SMOKE PRE.FAIL"
	case 0x180B:
		return "L31:DEF.SMOKE.TEMP"
	case 0x180C:
		return "L32:DEF.OUTLET S."
	case 0x180D:
		return "L33:DEF.OUTLET S."
	case 0x180E:
		return "L34:BACK S.FAILURE"
	case 0x180F:
		return "L35:BACK S.FAILURE"
	case 0x1810:
		return "L36:DEF.FLAME LOS"
	case 0x1811:
		return "L37:SU COM.FAIL"
	case 0x1812:
		return "L38:PCU COM.FAIL"
	case 0x1813:
		return "L39:BL OPEN FAIL"
	case 0x1814:
		return "L250:DEF.WATER MIS."
	case 0x1815:
		return "L251:MANOMETRE FAIL"
	case 0x1816:
		return "L255:FAIL UNKNOWN"
	case 0x1817:
		return "L254:FAIL UNKNOWN"
	case 0x2000:
		return "L1:DEF.COMP.PAC"
	case 0x2001:
		return "L2:DEF.V4V PAC"
	case 0x2002:
		return "L3:DEF.POMPE PAC"
	case 0x2003:
		return "L4:PAC HORS LIMIT"
	case 0x2004:
		return "L5:DEF.DEB.PAC 6"
	case 0x2005:
		return "L6:DEF.DEB.PAC 8"
	case 0x2006:
		return "L7:DEF.COM.PAC"
	case 0x2007:
		return "L8:DEF.S.SOR.COMP"
	case 0x2008:
		return "L9:DEF.H.P PAC"
	case 0x2009:
		return "L10:DEF.B.P PAC"
	case 0x200A:
		return "L11:DEF.PRES.SOURC"
	case 0x200B:
		return "L12:DEF.ANTI.SOUR."
	case 0x200C:
		return "L13:DEF.P.SOURCE"
	case 0x200D:
		return "L14:DEF.ANTI.COND."
	case 0x200E:
		return "L15:DEF.DEGIVRAGE"
	case 0x200F:
		return "L16:DEF.PROT.MOT."
	case 0x2010:
		return "L17:DEF.S.GAZ.CH."
	case 0x2011:
		return "L18:DEF.COM.PAC"
	case 0x2012:
		return "L19:DEF.S.DEP.PAC"
	case 0x2013:
		return "L20:DEF.S.RET.PAC"
	case 0x2014:
		return "L21:DEF.S.EXT.ENT."
	case 0x2015:
		return "L22:DEF.S.EXT.SOR."
	case 0x2016:
		return "L23:DEF.S.GAZ EXP."
	case 0x2017:
		return "L24:DEF.S.EVAPO."
	case 0x2018:
		return "L25:DEF.S.CONDENS."
	case 0x2019:
		return "L32:BL.USER.RESET"
	case 0x201A:
		return "L33:DEF.DEBIT"
	case 0x201B:
		return "L255:DEF.INCONNU"
	case 0x201C:
		return "L254:DEF.INCONNU"
	case 0xFFFF:
		return "no error"
	default:
		return "Unknown"
	}
}

// texte14 converts 7 words into a 14-character string.
func texte14(rawTable []uint16) interface{} {
	if len(rawTable) < 7 {
		return ""
	}
	var s strings.Builder
	for _, word := range rawTable {
		s.WriteRune(rune(word >> 8))
		s.WriteRune(rune(word & 0x00FF))
	}
	return s.String()
}

// dayMonth converts raw values to "DD/MM" format.
func dayMonth(rawTable []uint16) interface{} {
	if len(rawTable) < 2 {
		return "00/00"
	}
	return fmt.Sprintf("%02d/%02d", rawTable[0], rawTable[1])
}

// fan converts a raw value to fan speed.
func fan(rawTable []uint16) interface{} {
	return int(rawTable[0] & 0x007F)
}

// writeDerogBitSimple converts a simple mode name to its bit value.
func writeDerogBitSimple(value string) []uint16 {
	if val, ok := derogNameToValue[value]; ok {
		return []uint16{val}
	}
	return nil
}

// jsonWeekSchedule converts a 21-word schedule into a JSON string.
func jsonWeekSchedule(rawTable []uint16) interface{} {
	if len(rawTable) < 21 {
		return "{}"
	}
	weekSchedule := make(map[int][]ScheduleEntry)
	for day := 0; day < 7; day++ {
		weekSchedule[day] = daySchedule(rawTable[day*3 : (day+1)*3])
	}

	jsonResult, err := json.Marshal(weekSchedule)
	if err != nil {
		return "{}"
	}
	return string(jsonResult)
}

// dayMonthYear converts raw values to "DD/MM/YY" format.
func dayMonthYear(rawTable []uint16) interface{} {
	if len(rawTable) < 3 {
		return "00/00/00"
	}
	return fmt.Sprintf("%02d/%02d/%02d", rawTable[0], rawTable[1], rawTable[2])
}

// baseEcs converts base_ecs state to a JSON string.
func baseEcs(rawTable []uint16) interface{} {
	val := rawTable[0]
	result := map[string]bool{
		"AUX_pump":           val&baseecsAuxPump != 0,
		"zone_A_pump_boiler": val&baseecsZoneAPumpBoiler != 0,
		"burner_1_2":         val&baseecsBurner1_2 != 0,
		"burner_1_1":         val&baseecsBurner1_1 != 0,
		"zone_A_pump":        val&baseecsZoneAPump != 0,
		"DHW_pump":           val&baseecsDhwPump != 0,
		"Alarm_burner":       val&baseecsAlarmBurner != 0,
		"valve":              val&baseecsValve != 0,
	}
	jsonResult, err := json.Marshal(result)
	if err != nil {
		return ""
	}
	return string(jsonResult)
}

// unit converts a raw word value to a signed integer.
func unit(rawTable []uint16) interface{} {
	rawValue := rawTable[0]
	sign := 1
	if rawValue&0x8000 != 0 {
		sign = -1
	}
	return sign * int(rawValue&0x7FFF)
}

// tenth converts a raw word value to a float, dividing by ten.
func tenth(rawTable []uint16) interface{} {
	rawValue := rawTable[0]
	if rawValue == 0xFFFF {
		return nil
	}
	sign := 1.0
	if rawValue&0x8000 != 0 {
		sign = -1.0
	}
	return sign * float64(rawValue&0x7FFF) / 10.0
}

// offOn converts a 0/1 value to "off" or "on".
func offOn(rawTable []uint16) interface{} {
	if rawTable[0] == 0 {
		return "off"
	}
	return "on"
}

// writeUnit converts an integer value to a modbus value.
func writeUnit(value string) []uint16 {
	intValue, err := strconv.Atoi(value)
	if err != nil {
		return nil
	}
	return []uint16{uint16(intValue)}
}

// writeTenth converts a float value to a modbus value.
func writeTenth(value string) []uint16 {
	floatValue, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return nil
	}
	intValue := int(floatValue * 10)
	if intValue < 0 {
		intValue = int(math.Abs(float64(intValue))) | 0x8000
	}
	return []uint16{uint16(intValue)}
}

// hoursMinutes converts raw values to "HH:MM" format.
func hoursMinutes(rawTable []uint16) interface{} {
	if len(rawTable) < 2 {
		return "00:00"
	}
	return fmt.Sprintf("%02d:%02d", rawTable[0], rawTable[1])
}

// unitAndTen combines two words into a single value.
func unitAndTen(rawTable []uint16) interface{} {
	if len(rawTable) < 2 {
		return 0
	}
	return int(rawTable[0]) + 10*int(rawTable[1])
}

// anticipation converts a value, returning nil if it's 101.
func anticipation(rawTable []uint16) interface{} {
	if rawTable[0] == 101 {
		return nil
	}
	return tenth(rawTable)
}

// footprint converts a value, returning nil if it's 150.
func footprint(rawTable []uint16) interface{} {
	if rawTable[0] == 150 {
		return nil
	}
	return tenth(rawTable)
}

const (
	bitAntifreeze      = 1
	bitNight           = 2
	bitDay             = 4
	bitAuto            = 8
	bitDHW             = 16
	bitEndOfProgram    = 32
	bitDHWEndOfProgram = 64
	bitAllZone         = 128
)

// derogBitEnglish converts derogation bit flags to a human-readable string.
func derogBitEnglish(rawTable []uint16) interface{} {
	value := rawTable[0]
	var s strings.Builder
	if value&bitAntifreeze != 0 {
		s.WriteString("Antifreeze/vacation ")
	}
	if value&bitNight != 0 {
		s.WriteString("Night ")
	}
	if value&bitDay != 0 {
		s.WriteString("Day ")
	}
	if value&bitAuto != 0 {
		s.WriteString("Automatic ")
	}
	if value&bitDHW != 0 {
		s.WriteString("Water ")
	}
	if value&bitEndOfProgram != 0 {
		s.WriteString("until the end of program ")
	}
	if value&bitDHWEndOfProgram != 0 {
		s.WriteString("until the end of program (warm water) ")
	}
	if value&bitAllZone != 0 {
		s.WriteString("all zones")
	}
	return strings.TrimSpace(s.String())
}

// derogBitSimpleEnglish converts derogation bit flags to a simple mode string.
func derogBitSimpleEnglish(rawTable []uint16) interface{} {
	value := rawTable[0]
	if value&bitAntifreeze != 0 {
		return "Vacation"
	}
	if value&bitNight != 0 {
		return "Night"
	}
	if value&bitDay != 0 {
		return "Day"
	}
	if value&bitAuto != 0 {
		return "Automatic"
	}
	return ""
}

// power calculates power from three words (MWh, kWh, Wh).
func power(rawTable []uint16) interface{} {
	if len(rawTable) < 3 || rawTable[0] == 0xFFFF || rawTable[1] == 0xFFFF || rawTable[2] == 0xFFFF {
		return nil
	}
	return (int(rawTable[0])*1000+int(rawTable[1]))*1000 + int(rawTable[2])
}

// decreaseEnglish converts a flag to "stop" or "decreasing".
func decreaseEnglish(rawTable []uint16) interface{} {
	if rawTable[0] == 0 {
		return "stop"
	}
	return "decreasing"
}
