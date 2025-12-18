package system

import (
	"errors"
	"go/token"
	"strings"

	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// AutoCodeStruct is the initial version of the automated code tool structure
type AutoCodeStruct struct {
	StructName         string   `json:"structName"`         // Struct Name
	TableName          string   `json:"tableName"`          // Table Name
	PackageName        string   `json:"packageName"`        // Package Name
	HumpPackageName    string   `json:"humpPackageName"`    // Go File Name
	Abbreviation       string   `json:"abbreviation"`       // Struct Abbreviation
	Description        string   `json:"description"`        // Struct Chinese Name
	AutoCreateApiToSql bool     `json:"autoCreateApiToSql"` // Auto Create API to SQL
	AutoCreateResource bool     `json:"autoCreateResource"` // Auto Create Resource
	AutoMoveFile       bool     `json:"autoMoveFile"`       // Auto Move File
	BusinessDB         string   `json:"businessDB"`         // Business Database
	Fields             []*Field `json:"fields,omitempty"`
	HasTimer           bool
	DictTypes          []string `json:"-"` // Dictionary Types
	Package            string   `json:"package"`
	PackageT           string   `json:"-"` // Package Test
	NeedSort           bool     `json:"-"` // Need Sort
	HasPic             bool     `json:"-"` // Has Picture
	HasRichText        bool     `json:"-"` // Has Rich Text
	HasFile            bool     `json:"-"` // Has File
	NeedJSON           bool     `json:"-"` // Need JSON
}

func (a *AutoCodeStruct) Pretreatment() {
	a.KeyWord()
	a.SuffixTest()
}

// KeyWord handles the Go keyword by adding an underscore to prevent compilation errors
func (a *AutoCodeStruct) KeyWord() {
	if token.IsKeyword(a.Abbreviation) {
		a.Abbreviation = a.Abbreviation + "_"
	}
}

// SuffixTest handles the "_test" suffix
func (a *AutoCodeStruct) SuffixTest() {
	if strings.HasSuffix(a.HumpPackageName, "test") {
		a.HumpPackageName = a.HumpPackageName + "_"
	}
}

type Field struct {
	FieldName       string `json:"fieldName"`       // Field Name
	FieldDesc       string `json:"fieldDesc"`       // Chinese Name
	FieldType       string `json:"fieldType"`       // Field Data Type
	FieldJson       string `json:"fieldJson"`       // Field JSON
	DataTypeLong    string `json:"dataTypeLong"`    // Database Field Length
	Comment         string `json:"comment"`         // Database Field Description
	ColumnName      string `json:"columnName"`      // Database Column Name
	FieldSearchType string `json:"fieldSearchType"` // Search Condition
	DictType        string `json:"dictType"`        // Dictionary Type
	Require         bool   `json:"require"`         // Required
	ErrorText       string `json:"errorText"`       // Error Message
	Clearable       bool   `json:"clearable"`       // Clearable
	Sort            bool   `json:"sort"`            // Sortable
}

var ErrAutoMove error = errors.New("Code created and file moved successfully")

type SysAutoCode struct {
	global.GVA_MODEL
	PackageName string `json:"packageName" gorm:"comment:Package Name"`
	Label       string `json:"label" gorm:"comment:Display Name"`
	Desc        string `json:"desc" gorm:"comment:Description"`
}

type AutoPlugReq struct {
	PlugName    string         `json:"plugName"` // Must start with uppercase
	Snake       string         `json:"snake"`    // Automatically converted to snake case for backend
	RouterGroup string         `json:"routerGroup"`
	HasGlobal   bool           `json:"hasGlobal"`
	HasRequest  bool           `json:"hasRequest"`
	HasResponse bool           `json:"hasResponse"`
	NeedModel   bool           `json:"needModel"`
	Global      []AutoPlugInfo `json:"global,omitempty"`
	Request     []AutoPlugInfo `json:"request,omitempty"`
	Response    []AutoPlugInfo `json:"response,omitempty"`
}

func (a *AutoPlugReq) CheckList() {
	a.Global = bind(a.Global)
	a.Request = bind(a.Request)
	a.Response = bind(a.Response)
}

func bind(req []AutoPlugInfo) []AutoPlugInfo {
	var r []AutoPlugInfo
	for _, info := range req {
		if info.Effective() {
			r = append(r, info)
		}
	}
	return r
}

type AutoPlugInfo struct {
	Key  string `json:"key"`
	Type string `json:"type"`
	Desc string `json:"desc"`
}

func (a AutoPlugInfo) Effective() bool {
	return a.Key != "" && a.Type != "" && a.Desc != ""
}
