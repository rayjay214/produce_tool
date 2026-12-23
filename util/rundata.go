package util

import (
	"fmt"
	log "github.com/sirupsen/logrus"
	"produce_tool/conf"
	"produce_tool/db"
	"produce_tool/model"
	"produce_tool/network"
	"reflect"
	"strings"
	"sync"
	"time"
)

type TestItem struct {
	Desc         string
	ModelColName string //对应tableview中model的属性名
	AtCmd        string
	ReturnKey    []string
	ShowKey      string
	Timeout      int //超时时间毫秒
	IsShow       bool
}

type PassParam struct {
	str        string
	stopReader bool
	stopWriter bool
	stopCh     chan struct{}
	mu         sync.Mutex
}

func NewPassParam() *PassParam {
	return &PassParam{
		stopCh: make(chan struct{}),
	}
}

var SelectedDeviceType model.DeviceTypeInfo

var allTestItems []TestItem
var allModifyDeviceItems []TestItem

// 用于sn对比工具
var compareSnTestItems []TestItem
var compareSnWithModeTestItems []TestItem

// 用于写号工具
var readSnTestItems []TestItem

// 用于写IMEI工具
var readImeiTestItems []TestItem

// 用于录音测试工具
var recordTestItems []TestItem

var CurrTestItems []TestItem

var LastPassParam map[string]*PassParam

var LastGsensorPassParam map[string]*PassParam
var LastLightPassParam map[string]*PassParam

var CompareVersion string
var CompareMainIp string
var CompareViceIp string

var PoweroffAfterTest bool
var IsUsbMode bool

func init() {
	allTestItems = []TestItem{
		{"开启回显", "Back", "ATE1\r\n", []string{"OK"}, "", 2000, false},
		{"版本号", "Version", "AT+ATI\r\n", []string{"OK"}, "ATI\r\n", 2000, true},
		{"SIM卡", "Sim", "AT+CCID\r\n", []string{"OK", "ERROR"}, "AT+CCID", 2000, true},
		{"IMEI", "Imei", "AT+IMEI\r\n", []string{"OK", "ERROR"}, "AT+IMEI", 2000, true},
		{"SN", "Sn", "AT+SN?\r\n", []string{"OK", "ERROR"}, "SN:", 2000, true},
		{"信号", "Signal", "AT+CSQ\r\n", []string{"OK", "ERROR"}, "+CSQ:", 2000, true},
		{"卫星", "Gps", "AT+GPS\r\n", []string{"OK"}, "+GPS", 2000, true},
		{"温度", "Temp", "AT+TEMP\r\n", []string{"OK", "ERROR"}, "TEMP=", 3000, true},
		{"WIFI", "Wifi", "AT+WF\r\n", []string{"OK", "ERROR"}, "wifi test:", 6000, true},
		{"副IP地址", "ViceIp", "AT+IP2?\r\n", []string{"OK", "ERROR"}, "IP2:", 1000, true},
		{"电量", "Power", "AT+STATUS\r\n", []string{"ADC"}, "AT+STATUS", 1000, true},
		{"重力", "Gsensor", "AT+GS\r\n", []string{"move", "still"}, "AT+GS", 2000, true},
		{"设置型号", "SetType", "AT+SET=\r\n", []string{"OK", "ERROR"}, "\n\rat+set=", 2000, true},
		{"设置主IP", "MainIpWrite", "AT^MSG=server#%v#\r\n", []string{"OK", "ERROR"}, "IP=", 2000, true},
		{"IP地址", "MainIp", "AT+IP?\r\n", []string{"OK", "ERROR"}, "IP:", 1000, true}, //放到设置型号后面
		{"光感", "Light", "AT+PX\r\n", []string{"put on", "fall off"}, "AT+PX", 1000, true},
		{"设置副IP", "ViceIpWrite", "AT+IP2=%v\r\n", []string{"OK", "ERROR"}, "IP2=", 1000, true},
		{"设置协议", "ProtocolWrite", "AT+JT808=%v\r\n", []string{"success"}, "AT+JT808=", 1000, true}, //写放到读前面
		{"协议", "Protocol", "AT+JT808?\r\n", []string{"OK"}, "+JT808:", 1000, true},
		{"设置APN", "ApnWrite", "AT+APN=%v\r\n", []string{"OK"}, "APN=", 1000, true},
		{"设置WIFI优先", "WifiPriorWrite", "AT+DWYXJ=%v\r\n", []string{"OK"}, "AT+DWYXJ=", 1000, true},
	}

	allModifyDeviceItems = []TestItem{
		{"IMEI", "Imei", "AT+WIMEI=%v\r\n", []string{"OK", "ERROR"}, "AT+IMEI", 1000, true},
		{"SN", "Sn", "AT+SN=%v\r\n", []string{"OK", "ERROR"}, "SN:", 1000, true},
		{"设置型号", "SetType", "AT+SET=%v\r\n", []string{"OK", "ERROR"}, "\n\rat+set=", 1000, true},
		{"设置副IP", "ViceIpWrite", "AT+IP2=%v\r\n", []string{"OK", "ERROR"}, "IP2=", 1000, false},
		{"设置协议", "ProtocolWrite", "AT+JT808=%v\r\n", []string{"OK", "ERROR"}, "AT+JT808=", 1000, true},
		{"设置主IP", "MainIpWrite", "AT^MSG=server#%v#\r\n", []string{"OK", "ERROR"}, "IP=", 2000, true},
		{"设置APN", "ApnWrite", "AT+APN=%v\r\n", []string{"OK"}, "APN=", 1000, true},
		{"设置WIFI优先", "WifiPriorWrite", "AT+DWYXJ=%v\r\n", []string{"OK"}, "AT+DWYXJ=", 1000, true},
	}

	compareSnTestItems = []TestItem{
		{"开启回显", "Back", "ATE1\r\n", []string{"OK"}, "", 200, false},
		{"IMEI", "Imei", "AT+IMEI\r\n", []string{"OK", "ERROR"}, "AT+IMEI", 200, true},
		{"SN", "Sn", "AT+SN?\r\n", []string{"OK", "ERROR"}, "SN:", 200, true},
	}

	compareSnWithModeTestItems = []TestItem{
		{"开启回显", "Back", "ATE1\r\n", []string{"OK"}, "", 200, false},
		{"IMEI", "Imei", "AT+IMEI\r\n", []string{"OK", "ERROR"}, "AT+IMEI", 200, true},
		{"SN", "Sn", "AT+SN?\r\n", []string{"OK", "ERROR"}, "SN:", 200, true},
		{"MODE", "Mode", "AT+MODE=0\r\n", []string{"OK", "ERROR"}, "MODE:", 500, true},
	}

	readSnTestItems = []TestItem{
		//{"开启回显", "Back", "ATE1\r\n", []string{"OK"}, "", 2000, false},
		{"SN", "Sn", "AT+SN?\r\n", []string{"OK", "ERROR"}, "SN:", 2000, true},
	}

	readImeiTestItems = []TestItem{
		{"开启回显", "Back", "ATE1\r\n", []string{"OK"}, "", 5000, false},
		{"IMEI", "Imei", "AT+IMEI\r\n", []string{"OK", "ERROR"}, "AT+IMEI", 200, true},
	}

	recordTestItems = []TestItem{
		{"录音测试", "Record", "AT+CREC\r\n", []string{"OK", "ERROR"}, "+CREC:0", 200, true},
	}

	OpenAllPorts()
	LastPassParam = make(map[string]*PassParam, 0)
	LastGsensorPassParam = make(map[string]*PassParam, 0)
	LastLightPassParam = make(map[string]*PassParam, 0)
}

func GetModifyDeviceItem(colDesc string) *TestItem {
	for _, item := range allModifyDeviceItems {
		if item.ModelColName == colDesc {
			return &item
		}
	}
	return nil
}

func GetTestItems() []TestItem {
	return CurrTestItems
}

func GetAllTestItems() []TestItem {
	return allTestItems
}

func GetCompareSnTestItems() []TestItem {
	return compareSnTestItems
}

func GetCompareSnWithModeTestItems() []TestItem {
	return compareSnWithModeTestItems
}

func GetReadSnTestItems() []TestItem {
	return readSnTestItems
}

func GetReadImeiTestItems() []TestItem {
	return readImeiTestItems
}

func GetRecodTestItems() []TestItem {
	return recordTestItems
}

func GetTestItem(desc string) []TestItem {
	//回显是无论如何都要返回的
	items := make([]TestItem, 0)
	items = append(items, CurrTestItems[0])
	for _, item := range CurrTestItems {
		if item.Desc == desc {
			items = append(items, item)
			return items
		}
	}
	return nil
}

func setBit(num, pos int) int {
	mask := 1 << uint(pos)
	return num | mask
}

/*
 * 写入设备功能位序说明
 * -------------------------------------------------------------------------------------------------------------------------------------------------
 * |   0     |   1    |   2    |   3    |   4    |   5     |   6    |   7      |   8    |   9    |   10   |   11    |   12    |   13    |    14    |
 * -------------------------------------------------------------------------------------------------------------------------------------------------
 * | 周期定位  | 监听   |短信设置  |防拆报警 | 震动报警 | 低电报警 | 超速报警 | 支持灯控  | ACC    | 继电器  |   录音  | 单片机   |  急加速  |   急减速  |   急转弯  |
 * -------------------------------------------------------------------------------------------------------------------------------------------------
 *
 * at+set=功能,版本,IP:端口
 * eg：at+set=00000000,SK,192.168.1.1:9000
 *
 */
func GetWriteTypeParam() string {
	devFunc := 0
	if SelectedDeviceType.Listen > 0 {
		devFunc = setBit(devFunc, 1)
	}
	if SelectedDeviceType.Sms > 0 {
		devFunc = setBit(devFunc, 2)
	}
	if SelectedDeviceType.TamperAlarm > 0 {
		devFunc = setBit(devFunc, 3)
	}
	if SelectedDeviceType.ShakeAlarm > 0 {
		devFunc = setBit(devFunc, 4)
	}
	if SelectedDeviceType.LowpowerAlarm > 0 {
		devFunc = setBit(devFunc, 5)
	}
	if SelectedDeviceType.OverSpeedAlarm > 0 {
		devFunc = setBit(devFunc, 6)
	}
	if SelectedDeviceType.LightControl > 0 {
		devFunc = setBit(devFunc, 7)
	}
	if SelectedDeviceType.Recording > 0 {
		devFunc = setBit(devFunc, 10)
	}
	if SelectedDeviceType.RapidAccleAlarm > 0 {
		devFunc = setBit(devFunc, 12)
	}
	if SelectedDeviceType.RapidDecleAlarm > 0 {
		devFunc = setBit(devFunc, 13)
	}
	if SelectedDeviceType.SharpTurnAlarm > 0 {
		devFunc = setBit(devFunc, 14)
	}

	if SelectedDeviceType.DeviceType == "" || SelectedDeviceType.MainIp == "" || SelectedDeviceType.MainPort == "" {
		return ""
	}

	param := fmt.Sprintf("%08x,%s,%s:%s", devFunc, SelectedDeviceType.DeviceType, SelectedDeviceType.MainIp, SelectedDeviceType.MainPort)
	log.Infof("settype param is %v", param)
	return param
}

func SyncTestItems() {
	CurrTestItems = make([]TestItem, 0)
	for _, item := range allTestItems {
		switch item.ModelColName {
		case "Back":
			CurrTestItems = append(CurrTestItems, item)
		case "Version":
			CurrTestItems = append(CurrTestItems, item)
		case "Sim":
			if SelectedDeviceType.SimOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "Imei":
			if SelectedDeviceType.ImeiOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "Sn":
			if SelectedDeviceType.SnOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "Signal":
			if SelectedDeviceType.SignalOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "Gps":
			if SelectedDeviceType.GpsOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "Gsensor":
			if SelectedDeviceType.GsensorOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "Wifi":
			if SelectedDeviceType.WifiOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "Light":
			if SelectedDeviceType.LightOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "SetType":
			if SelectedDeviceType.SetTypeOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "MainIp":
			if SelectedDeviceType.MainIpReadOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "ViceIp":
			if SelectedDeviceType.ViceIpReadOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "ViceIpWrite":
			if SelectedDeviceType.ViceIpWriteOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "Power":
			if SelectedDeviceType.PowerOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "Temp":
			if SelectedDeviceType.TempOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "Protocol":
			if SelectedDeviceType.ProtocolOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "ProtocolWrite":
			if SelectedDeviceType.ProtocolWriteOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "MainIpWrite":
			if SelectedDeviceType.MainIpWriteOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "ApnWrite":
			if SelectedDeviceType.ApnWriteOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		case "WifiPriorWrite":
			if SelectedDeviceType.WifiPriorWriteOpen > 0 {
				CurrTestItems = append(CurrTestItems, item)
			}
		}
	}
}

func DoFinish(myport *MyPort, item *MyTableRow) {
	rvTableRow := reflect.ValueOf(item)
	if rvTableRow.Kind() == reflect.Ptr {
		rvTableRow = rvTableRow.Elem()
	}
	rtTableRow := rvTableRow.Type()

	rvDeviceType := reflect.ValueOf(SelectedDeviceType)
	if rvDeviceType.Kind() == reflect.Ptr {
		rvDeviceType = rvDeviceType.Elem()
	}
	//rtDeviceType := rvDeviceType.Type()

	bPass := true
	for i := 0; i < rvTableRow.NumField(); i++ {
		fieldValueTableRow := rvTableRow.Field(i)
		fieldTypeTableRow := rtTableRow.Field(i)

		if fieldTypeTableRow.Name == "Pass" || fieldTypeTableRow.Name == "Com" {
			continue
		}

		if fieldTypeTableRow.Name == "Version" {
			if ContainsOne(fieldValueTableRow.String(), "失败", "超时", "等待") {
				bPass = false
				break
			}
			continue
		}

		switchName := fieldTypeTableRow.Name + "Open"
		if fieldTypeTableRow.Name == "MainIp" || fieldTypeTableRow.Name == "ViceIp" {
			switchName = fieldTypeTableRow.Name + "ReadOpen"
		}

		if rvDeviceType.FieldByName(switchName).Int() <= 0 {
			continue
		}

		if ContainsOne(fieldValueTableRow.String(), "失败", "超时", "等待") {
			bPass = false
		}

		if fieldValueTableRow.String() == "" {
			bPass = false
		}
	}

	if bPass && (item.Sn != "" || item.Imei != "") {
		conf.CntMutex.Lock()
		conf.PassedCnt += 1
		conf.CntMutex.Unlock()

		go SaveResultToMysql(*item, "通过")
		go SaveResultToCsv(*item, "通过")
	}

	if bPass && item.Sn != "13100018888" && CompareVersion != "" && PoweroffAfterTest {
		fmt.Printf("begin to close %v\n", item.Sn)
		DoCloseDevice(myport, item.Sn)
	}

}

func makeRecord(item MyTableRow, result string) db.TestRecord {
	record := db.TestRecord{}
	record.Pass = result
	record.CreateTime = time.Now()
	record.Version = item.Version
	record.Sim = item.Sim
	record.Sn = strings.Trim(strings.Trim(item.Sn, "写入成功("), ")")
	record.Imei = strings.Trim(strings.Trim(item.Imei, "写入成功("), ")")
	record.Signal = item.Signal
	record.Gps = item.Gps
	record.Gsensor = item.Gsensor
	record.Wifi = item.Wifi
	record.MainIp = item.MainIp
	record.ViceIp = item.ViceIp
	record.SetType = item.SetType
	record.Power = item.Power
	record.Protocol = item.Protocol
	record.SetMainIp = item.MainIpWrite
	record.SetViceIp = item.ViceIpWrite
	record.Operator = network.Username
	record.UploadWay = "0"
	record.PlanId = uint(network.CurrentPlan.Id)
	record.SetApn = item.ApnWrite
	record.SetWifiPrior = item.WifiPriorWrite
	return record
}

func SaveResultToMysql(item MyTableRow, result string) {
	record := makeRecord(item, result)
	db.InsertRecordMysql(record)
}

func SaveResultToExcel(item MyTableRow, result string) {
	record := makeRecord(item, result)
	db.InsertRecordExcel(record)
}

func SaveResultToCsv(item MyTableRow, result string) {
	record := makeRecord(item, result)
	db.InsertRecordCsv(record)
}
