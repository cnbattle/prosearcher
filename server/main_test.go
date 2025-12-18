package main

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/tidwall/gjson"
)

func TestXxx(t *testing.T) {
	str := `{"user_basic_information": {
"1":"11","2":"22","3":"33"
}, "company_basic_information": "Iron EagleX, Inc. is headquartered in Tampa, Florida, United States. It operates in the defense and intelligence industry, specializing in artificial intelligence, machine learning, cybersecurity, software development, and cloud services. The company was founded in January 2017 and has been in business for approximately 7 years. Its mission is to innovate relentlessly, support decisively, and lead boldly across all domains of modern warfare and intelligence operations.", "user_extensive_information": "No relevant information found.", "company_advanced_information": "Iron EagleX, Inc. was recently acquired by General Dynamics Information Technology (GDIT) on September 9, 2024, expanding GDIT's portfolio in AI, ML, cybersecurity, and software development. The company has participated in significant contracts with the U.S. Special Operations Command and focuses on advanced mission capabilities in AI and cybersecurity."}`
	resp := gjson.Parse(str)

	newMap := make(map[string]string)
	resp.ForEach(func(key, value gjson.Result) bool {
		switch value.Type {
		case gjson.String:
			newMap[key.Str] = value.String()
		case gjson.JSON:
			newValue := ""
			value.ForEach(func(key, value gjson.Result) bool {
				newValue += key.Str + ":" + value.String() + ", "
				return true
			})
			newMap[key.Str] = newValue[:len(newValue)-2]
		default:
			newMap[key.Str] = value.String()
		}
		return true
	})
	newStr, _ := json.Marshal(newMap)

	fmt.Println("newStr", string(newStr))
}
