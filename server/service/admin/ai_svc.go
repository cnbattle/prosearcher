package admin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"cnbattle.com/ai"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"github.com/flipped-aurora/gin-vue-admin/server/model/admin"
	adminReq "github.com/flipped-aurora/gin-vue-admin/server/model/admin/request"
	"github.com/flipped-aurora/gin-vue-admin/server/model/system"
	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	"github.com/tidwall/gjson"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

var pplxModel = "llama-3.1-sonar-large-128k-online"

// `You are a research analyst that assist me in web searches about target companies and key personnel of the companies.
// Target company: XXX
// Target company website: YYY
// You will search the web for the following information and group the summary in these categories:
// Company's basic information: location, industry, establish year, years in business, owner and key personnel, mission
// Company's advanced information: recent development and announcement, community presence such as donation and sponsorship, seminar and conferences, business associations, and other business related activities in the past year
// Owner business information: name, location, years in position, education, publication, expertise, past experiences
// Owner personal information: hobbies, volunteer activities, families, pets, political views, social advocates
// You will need to include the following websites in your search:
// Company websites, including the "about" and "leadership/team" pages
// Company Linkedin
// Owner Linkedin
// Owner social media
// Yelp and other review websites if applicable`
var pplxPrompts = "" // useless

var openaiModel = "gpt-4o-mini" // actually read from dictionary table

// `You are an email assistant. You need to write a friendly email for me based on the company information and my information I gave you. If my information is related to the company information, it should be a friendly email to me and the company's similar interests or managers. Below I will send the company information and my information`
// var openaiPrompts = ""

type AiService struct {
}

// request analystText and highlights
func (AiService *AiService) Perplexityai(uid uint, req adminReq.PPLXParams) (result gin.H, err error) {
	analystText, informationSource, err := AiService.analyzeWithPPLX(uid, req)
	if err != nil {
		return nil, err
	}

	// analystText, err = AiService.refineWithOpenAI(req, analystText)
	// if err != nil {
	// 	return nil, err
	// }
	// global.GVA_LOG.Info("refineWithOpenAI: " + analystText)

	// sysDictionary := system.SysDictionary{}
	// global.GVA_DB.Where("type = ? ", "highlights").Preload("SysDictionaryDetails", func(db *gorm.DB) *gorm.DB {
	// 	return db.Where("status = ?", true).Order("sort")
	// }).First(&sysDictionary)

	// pool := ai.NewPool(len(sysDictionary.SysDictionaryDetails))
	// results := make(chan system.SysDictionaryDetail, len(sysDictionary.SysDictionaryDetails))
	// userInfoContent := AiService.genUserContent(uid, "")

	// for _, dict := range sysDictionary.SysDictionaryDetails {
	// 	pool.Add()
	// 	go AiService.requestHighlight(uid, userInfoContent, analystText, dict, pool, results)
	// }
	// go func() {
	// 	pool.Wait()
	// 	close(results)
	// }()
	// highlights := make([]system.SysDictionaryDetail, 0)
	// for item := range results {
	// 	highlights = append(highlights, item)
	// }

	userInfoContent := AiService.genUserContent(uid, "")
	sysDictionary := system.SysDictionary{}
	global.GVA_DB.Where("type = ? ", "highlights").First(&sysDictionary)
	sysDictionaryDetail := system.SysDictionaryDetail{}
	global.GVA_DB.Where("sys_dictionary_id = ? and value = ?", sysDictionary.ID, 5).First(&sysDictionaryDetail)
	highlightsText, err := AiService.requestHighlight(uid, userInfoContent, sysDictionaryDetail.Extend, analystText)
	if err != nil {
		return
	}

	var highlights map[string]string
	json.Unmarshal([]byte(highlightsText), &highlights)
	return gin.H{
		"highlights":        highlights,
		"analystText":       analystText,
		"informationSource": informationSource,
	}, nil
}

// Gen content meassage
func (AiService *AiService) GenMessage(uid uint, req adminReq.GenMessageParams) (result gin.H, err error) {
	content := fmt.Sprintf("Company baseinfo is:%v \n", req.AnalyzeText)
	handlerHighlights := "\n"
	for key, v := range req.HighlightsText {
		for _, id := range req.Highlights {
			if id == key {
				handlerHighlights += fmt.Sprintf("%v:%v \n", key, v)
			}
		}
	}
	if handlerHighlights != "" {
		content += fmt.Sprintf("Company highlights is:%v \n", handlerHighlights)
	}
	// merge user content
	content += fmt.Sprintf("\n %v \n", AiService.genUserContent(uid, req.TemplateName))

	dict, err := AiService.getFirstDict("openai-model")
	if err == nil {
		openaiModel = dict.Extend
	}
	openaiPrompts := AiService.getStylePrompts(req.Style, req.TemplateName)
	respJson, err := AiService.requestOpenAI(uid, openaiModel, openaiPrompts, content)
	if err != nil {
		return gin.H{}, err
	}
	genContent := respJson.Get("choices.0.message.content").String()
	if req.TemplateName != "" {
		var generatingTemplate admin.GeneratingTemplate
		err = global.GVA_DB.Where("title =?", req.TemplateName).First(&generatingTemplate).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// return gin.H{}, errors.New("templateName is not found")
		} else if err != nil {
			return gin.H{}, err
		} else {
			genContent = strings.ReplaceAll(generatingTemplate.Template, "{{LLM}}", genContent)
			genContent = strings.ReplaceAll(genContent, "{{NAME}}", req.OwnerName)
		}
	}
	return gin.H{
		"req":    req,
		"result": respJson.Value(),
		"resp":   genContent,
		"err":    err,
	}, err
}

// batch gen
func (AiService *AiService) GenMessageForContentCenter(db *gorm.DB, item *admin.ContentCenter) (result gin.H, err error) {

	// donot analyze heightlights
	if item.Status != 2 {
		AiService.GenHighlightsForContentCenter(db, item)
	}

	// if item.HighlightsText == nil {
	// 	pplxResp, err := AiService.Perplexityai(item.Uid, adminReq.PPLXParams{
	// 		ID:             item.ID,
	// 		CompanyName:    item.CompanyName,
	// 		CompanyWebsite: item.CompanyWebsite,
	// 		OwnerName:      item.OwnerName,
	// 	})
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	item.AnalyzeText = cast.ToString(pplxResp["analystText"])
	// 	item.InformationSource = cast.ToString(pplxResp["informationSource"])
	// 	item.HighlightsText, _ = json.Marshal(pplxResp["highlights"])
	// }
	// AiService.Highlights(item.Uid, adminReq.PPLXParams{ID: item.ID})

	content := fmt.Sprintf("Company baseinfo is:%v \n", item.AnalyzeText)

	handlerHighlights := AiService.parseHighlights(item)

	if handlerHighlights != "" {
		content += fmt.Sprintf("Company highlights is:%v \n", handlerHighlights)
	}
	if item.Instruction != "" {
		content += fmt.Sprintf("Company Instruction is:%v \n", item.Instruction)
	}
	if item.Industry != "" {
		content += fmt.Sprintf("Company Industry is:%v \n", item.Industry)
	}
	if item.Location != "" {
		content += fmt.Sprintf("Company Location is:%v \n", item.Location)
	}
	if item.OwnerName != "" {
		content += fmt.Sprintf("Owner name is:%v \n", item.OwnerName)
	}
	if item.OwnerInfo != "" {
		content += fmt.Sprintf("Owner info is:%v \n", item.OwnerInfo)
	}

	// merge user content
	content += fmt.Sprintf("\nthe text inside of <my-profile></my-profile> is my profile and information, it may be empty or not empty. If it is not empty, you should use this information when necessary. \n <my-profile>\n%v\n</my-profile> \n", AiService.genUserContent(item.Uid, item.TemplateName))

	dict, err := AiService.getFirstDict("openai-model")
	if err == nil {
		openaiModel = dict.Extend
	}

	openaiPrompts := AiService.getStylePrompts(item.Style, item.TemplateName)
	respJson, err := AiService.requestOpenAI(item.Uid, openaiModel, openaiPrompts, content)
	if err != nil {
		return nil, err
	}
	genContent := respJson.Get("choices.0.message.content").String()

	if item.TemplateName != "" {
		var generatingTemplate admin.GeneratingTemplate
		err = global.GVA_DB.Where("title =?", item.TemplateName).First(&generatingTemplate).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {

		} else if err != nil {
			return gin.H{}, err
		} else {
			genContent = strings.ReplaceAll(generatingTemplate.Template, "{{LLM}}", genContent)
			genContent = strings.ReplaceAll(genContent, "{{NAME}}", item.OwnerName)
		}
	}

	item.GeneratedContent = genContent
	item.Status = 9
	err = db.Save(&item).Error
	return
}

func (AiService *AiService) GenHighlightsForContentCenter(db *gorm.DB, item *admin.ContentCenter) (result gin.H, err error) {
	if item.AnalyzeText == "" {
		analystText, informationSource, err := AiService.analyzeWithPPLX(item.Uid, adminReq.PPLXParams{
			ID:             item.ID,
			CompanyName:    item.CompanyName,
			CompanyWebsite: item.CompanyWebsite,
			OwnerName:      item.OwnerName,
		})
		if err != nil {
			return nil, err
		}
		item.AnalyzeText = analystText
		item.InformationSource = informationSource
		item.Status = 1
		err = db.Save(&item).Error
		if err != nil {
			return nil, err
		}
	}

	if item.HighlightsText == nil {
		userInfoContent := AiService.genUserContent(item.Uid, "")
		sysDictionary := system.SysDictionary{}
		global.GVA_DB.Where("type = ? ", "highlights").First(&sysDictionary)
		sysDictionaryDetail := system.SysDictionaryDetail{}
		global.GVA_DB.Where("sys_dictionary_id = ? and value = ?", sysDictionary.ID, 5).First(&sysDictionaryDetail)
		highlightsText, err := AiService.requestHighlight(item.Uid, userInfoContent, sysDictionaryDetail.Extend, item.AnalyzeText)
		if err != nil {
			return nil, err
		}
		// var highlights map[string]string
		// json.Unmarshal([]byte(highlightsText), &highlights)
		item.HighlightsText = datatypes.JSON(highlightsText)
		item.Status = 2
		err = db.Save(&item).Error
		if err != nil {
			return nil, err
		}
	}
	if item.Status != 2 {
		item.Status = 2
		err = db.Save(&item).Error
		if err != nil {
			return nil, err
		}
	}
	return
}

// AnalyzeText batch one
func (AiService *AiService) AnalyzeText(uid uint, req adminReq.PPLXParams) (result gin.H, err error) {
	var cc admin.ContentCenter
	err = global.GVA_DB.Where("id =? and uid =?", req.ID, uid).First(&cc).Error
	if err != nil {
		return
	}
	if cc.AnalyzeText != "" {
		return gin.H{
			"content": cc.AnalyzeText,
		}, nil
	}

	analystText, informationSource, err := AiService.analyzeWithPPLX(uid, req)
	if err != nil {
		return nil, err
	}
	if req.ID > 0 {
		err = global.GVA_DB.Model(&admin.ContentCenter{}).
			Where("id =? and uid =?", req.ID, uid).
			Updates(map[string]any{
				"analyze_text":       analystText,
				"information_source": informationSource,
			}).Error
		if err != nil {
			return nil, err
		}
	}
	return gin.H{
		"content":           analystText,
		"informationSource": informationSource,
	}, nil
}

// Highlights batch second
func (AiService *AiService) Highlights(uid uint, req adminReq.PPLXParams) (result gin.H, err error) {
	var cc admin.ContentCenter
	err = global.GVA_DB.Where("id =? and uid =?", req.ID, uid).First(&cc).Error
	if err != nil {
		return
	}
	if cc.HighlightsText != nil {
		return gin.H{
			"highlights": ai.ParseJson(string(cc.HighlightsText.String())).Value(),
		}, nil
	}
	if cc.AnalyzeText == "" {
		AiService.AnalyzeText(uid, req)
	}
	userInfoContent := AiService.genUserContent(uid, "")
	sysDictionary := system.SysDictionary{}
	global.GVA_DB.Where("type = ? ", "highlights").First(&sysDictionary)
	sysDictionaryDetail := system.SysDictionaryDetail{}
	global.GVA_DB.Where("sys_dictionary_id = ? and value = ?", sysDictionary.ID, 5).First(&sysDictionaryDetail)
	highlightsText, err := AiService.requestHighlight(uid, userInfoContent, sysDictionaryDetail.Extend, cc.AnalyzeText)
	if err != nil {
		return
	}
	cc.HighlightsText = []byte(highlightsText)
	err = global.GVA_DB.Save(&cc).Error
	if err != nil {
		return
	}
	var highlights map[string]string
	json.Unmarshal(cc.HighlightsText, &highlights)
	return gin.H{
		"highlights": highlights,
	}, nil
}

func (AiService *AiService) getFirstDict(typeStr string) (system.SysDictionaryDetail, error) {
	sysDictionary := system.SysDictionary{}
	err := global.GVA_DB.Where("type = ? and status = ?", typeStr, true).Preload("SysDictionaryDetails", func(db *gorm.DB) *gorm.DB {
		return db.Where("status = ?", true).Order("sort")
	}).First(&sysDictionary).Error
	if err != nil {
		return system.SysDictionaryDetail{}, err
	}
	if len(sysDictionary.SysDictionaryDetails) >= 1 {
		return sysDictionary.SysDictionaryDetails[0], nil
	}
	return system.SysDictionaryDetail{}, errors.New("empty")
}

func (AiService *AiService) getDictForValueDict(typeStr string, value int) (system.SysDictionaryDetail, error) {
	sysDictionary := system.SysDictionary{}
	err := global.GVA_DB.Where("type = ? and status = ?", typeStr, true).First(&sysDictionary).Error
	if err != nil {
		return system.SysDictionaryDetail{}, err
	}
	sysDictionaryDetail := system.SysDictionaryDetail{}
	err = global.GVA_DB.Where("sys_dictionary_id = ? and value = ?", sysDictionary.ID, value).First(&sysDictionaryDetail).Error
	if err != nil {
		return system.SysDictionaryDetail{}, err
	}
	return sysDictionaryDetail, nil
}

func (AiService *AiService) requestHighlight(uid uint, userInfoContent, prompts, analystTest string) (string, error) {
	dict, err := AiService.getFirstDict("openai-model")
	if err == nil {
		openaiModel = dict.Extend
	}
	prompts += fmt.Sprintf("\nthe text inside of <my-profile></my-profile> is my profile and information, it may be empty or not empty. If it is not empty, you should use this information when necessary. \n <my-profile>\n%v\n</my-profile> \n", userInfoContent)
	respJson, err := AiService.requestOpenAI(uid, openaiModel, prompts, analystTest)
	if err != nil {
		return "", err
	}
	content := respJson.Get("choices.0.message.content").String()
	if strings.HasPrefix(content, "```json") {
		content = strings.ReplaceAll(content, "```json", "")
		content = strings.ReplaceAll(content, "```", "")
	}
	// Parse to string
	content = AiService.parseHighlightsStruct(content)
	return content, nil
}

func (AiService *AiService) parseHighlightsStruct(str string) string {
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
	return string(newStr)
}

func (AiService *AiService) requestOpenAI(uid uint, modelName, prompts, ask string) (result gjson.Result, err error) {
	req := map[string]any{
		"model": modelName, //"gpt-3.5-turbo",
		"messages": []map[string]any{
			{"role": "system", "content": prompts},
			{"role": "user", "content": ask},
		},
	}

	var log admin.AiRequestLog
	log.Scene = "openai"
	log.Uid = uid
	log.Model = modelName
	log.Prompts = prompts
	bodyByte, _ := json.Marshal(req)
	log.Body = ai.ToString(bodyByte)

	client := resty.New()
	resp, err := client.R().
		SetBody(req).
		SetHeader("Content-Type", "application/json").
		SetHeader("Authorization", "Bearer "+global.GVA_CONFIG.LLM.OpenaiSk).
		Post(global.GVA_CONFIG.LLM.OpenaiProxy)

	log.Resp = resp.String()
	global.GVA_DB.Create(&log)
	if err != nil {
		return gjson.Result{}, err
	}

	respJson := ai.ParseJson(resp.String())
	return respJson, nil
}

func (AiService *AiService) requestPPLX(uid uint, modelName, prompts, ask string) (result gjson.Result, err error) {
	req := map[string]any{
		"model": modelName, // "llama-3-70b-instruct",
		"messages": []map[string]any{
			{"role": "system", "content": prompts},
			{"role": "user", "content": ask},
		},
	}
	var log admin.AiRequestLog
	log.Scene = "pplx"
	log.Uid = uid
	log.Model = modelName
	log.Prompts = prompts
	bodyByte, _ := json.Marshal(req)
	log.Body = ai.ToString(bodyByte)

	client := resty.New()
	resp, err := client.R().
		SetBody(req).
		SetHeaders(map[string]string{
			"authorization": "Bearer " + global.GVA_CONFIG.LLM.PPLXSk,
			"accept":        "application/json",
			"content-type":  "application/json",
			"Host":          "api.perplexity.ai",
			"user-agent":    "Apifox/1.0.0 (https://apifox.com)",
			"Connection":    "keep-alive",
		}).
		Post(global.GVA_CONFIG.LLM.PPLXProxy)

	if err != nil {
		return gjson.Result{}, err
	}
	log.Resp = resp.String()
	err = global.GVA_DB.Create(&log).Error
	if err != nil {
		return gjson.Result{}, err
	}

	respJson := ai.ParseJson(resp.String())
	return respJson, nil
}

func (AiService *AiService) parseHighlights(item *admin.ContentCenter) string {
	handlerHighlights := "\n"
	var highlights map[string]string
	json.Unmarshal(item.HighlightsText, &highlights)
	ids := make([]string, 0)
	json.Unmarshal(item.Highlights, &ids)
	idsLen := len(ids)
	for key, v := range highlights {
		if idsLen == 0 {
			ids = append(ids, key)
			handlerHighlights += fmt.Sprintf("%v:%v \n", key, v)
		} else {
			for _, id := range ids {
				if id == key {
					handlerHighlights += fmt.Sprintf("%v:%v \n", key, v)
				}
			}
		}

	}
	item.Highlights, _ = json.Marshal(ids)
	return handlerHighlights
}

// get prompts combined from Style + OpenAI prompt dict
func (AiService *AiService) getStylePrompts(id uint, templateName string) string {
	var basePrompts system.SysDictionaryDetail
	if len(templateName) > 0 {
		basePrompts, _ = AiService.getDictForValueDict("openai-prompts", 2)
	} else {
		basePrompts, _ = AiService.getDictForValueDict("openai-prompts", 1)
	}
	var style admin.StyleLibrary
	global.GVA_DB.Where("id = ? ", id).First(&style)
	return basePrompts.Extend + "\n" + style.Prompts
}

func (AiService *AiService) requestSerper(uid uint, bodyStr string) (result gjson.Result, err error) {

	var log admin.AiRequestLog
	log.Scene = "serper"
	log.Uid = uid
	log.Model = ""
	log.Prompts = ""
	log.Body = bodyStr

	url := "https://google.serper.dev/search"
	method := "POST"
	client := &http.Client{}
	req, err := http.NewRequest(method, url, strings.NewReader(bodyStr))
	if err != nil {
		return gjson.Result{}, err
	}
	req.Header.Add("X-API-KEY", global.GVA_CONFIG.LLM.SerperApiKey)
	req.Header.Add("Content-Type", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return gjson.Result{}, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return gjson.Result{}, err
	}

	log.Resp = string(body)
	global.GVA_DB.Create(&log)

	return ai.ParseJson(string(body)), nil
}

func (AiService *AiService) requestSerperOfStep(uid uint, req adminReq.PPLXParams, bodyStr string, targetStr string, step uint) (
	stepAnalystText, linkStr string, err error) {
	resp, err := AiService.requestSerper(uid, bodyStr)
	if err != nil {
		return "", "", err
	}
	mergeSerpreText := map[string]admin.SerperOrganic{}
	for _, v := range resp.Array() {
		j := 0
		for _, organic := range v.Get("organic").Array() {
			if organic.Get("title").Exists() {
				_, ok := mergeSerpreText[organic.Get("link").String()]
				if ok {
					continue
				}
				mergeSerpreText[organic.Get("link").String()] = admin.SerperOrganic{
					Title: organic.Get("title").String(),
					Link:  organic.Get("link").String(),
				}
				j++
			}
			if j >= 3 {
				break
			}
		}
		if len(mergeSerpreText) == 9 { // get at most 9 urls per set
			break
		}
	}
	linkStr = ""
	for _, v := range mergeSerpreText {
		linkStr += "  \n " + v.Link
	}

	var ask string
	switch step {
	// 3 request company ceo / owner info
	// 4 request company ceo / owner personal hobbies,family background,education background working experienc
	case 3, 4:
		ask = fmt.Sprintf(`You are a research analyst that assist me in web searches for detailed information about the target person: %v,  you need to get the following information for me: %v . \n In order to get the data, you need to visit the website %v and the following URL list: %v`, req.OwnerName, targetStr, req.CompanyWebsite, linkStr)
	default: // step 1 and 2, request company info use this
		ask = fmt.Sprintf(`You are a research analyst that assist me in web searches for detailed information about the target company and key personnel of the company. Target company: %v, you need to get the following information for me: %v . \n In order to get the data, you need to visit the official website %v and the following URL list: %v`, req.CompanyName, targetStr, req.CompanyWebsite, linkStr)
	}

	// get pplx model from dict table
	dict, err := AiService.getFirstDict("pplx-model")
	if err == nil {
		pplxModel = dict.Extend
	}

	respJSON, err := AiService.requestPPLX(uid,
		pplxModel, // or get from dict table in db
		"", ask)
	if err != nil {
		return "", "", err
	}

	stepAnalystText = respJSON.Get("choices.0.message.content").String()
	return
}

// Analyze with PPLX
func (AiService *AiService) analyzeWithPPLX(uid uint, req adminReq.PPLXParams) (analystText, informationSource string, err error) {
	companyName := req.CompanyName
	ownerName := req.OwnerName
	// step 1
	bodyStr := fmt.Sprintf(`[{"q":"%v company specialties"},{"q":"%v about us"},{"q":"%v location and industry"}]`, companyName, companyName, companyName)
	targetStr := "Company's Basic Information \n1.Location\n2.Industry\n3.Establish year\n4.Years in business\n5.Owner and key personnel\n6.Mission"
	stepAnalystText, linkStr, err := AiService.requestSerperOfStep(uid, req, bodyStr, targetStr, 1)
	if err != nil {
		return "", "", err
	}
	analystText += "\n\n" + stepAnalystText
	informationSource += linkStr

	// step 2
	bodyStr = fmt.Sprintf(`[{"q":"%v Recent developments"},{"q":"%v company announcements"},{"q":"%v business activities"}]`, companyName, companyName, companyName)
	targetStr = "Company's Advanced Information\n1.Recent development and announcement\n2.Community presence (donations and sponsorships)\n3.Seminars and conferences\n4.Business associations\n5.Other business-related activities in the past year"
	stepAnalystText, linkStr, err = AiService.requestSerperOfStep(uid, req, bodyStr, targetStr, 2)
	if err != nil {
		return "", "", err
	}
	analystText += "\n***\n" + stepAnalystText
	informationSource += linkStr

	// step 3
	if ownerName != "" {
		bodyStr = fmt.Sprintf(`[{"q":"%v %v"},{"q":"%v %v education background"},{"q":"%v %v working experience"}]`, companyName, ownerName, companyName, ownerName, companyName, ownerName)
	} else {
		bodyStr = fmt.Sprintf(`[{"q":"%v owner information"},{"q":"%v CEO founder education background"},{"q":"%v founder working experience"}]`, companyName, companyName, companyName)
	}
	targetStr = "Owner Business Information\n1.Name\n2.Location\n3.Years in position\n4.Education\n5.Publications\n6.Expertise\n7.Past experiences"
	stepAnalystText, linkStr, err = AiService.requestSerperOfStep(uid, req, bodyStr, targetStr, 3)
	if err != nil {
		return "", "", err
	}
	analystText += "\n***\n" + stepAnalystText
	informationSource += linkStr

	// step 4
	if ownerName != "" {
		bodyStr = fmt.Sprintf(`[{"q":"%v %v personal hobbies"},{"q":"%v %v family background"},{"q":"%v %v recent social activities"}]`, companyName, ownerName, companyName, ownerName, companyName, ownerName)
	} else {
		bodyStr = fmt.Sprintf(`[{"q":"%v owner founder personal hobbies"},{"q":"%v CEO founder family background"},{"q":"%v founder recent social activities"}]`, companyName, companyName, companyName)
	}
	targetStr = "Owner Personal Information\n1.Hobbies\n2.Social activities\n3.Family\n4.Pets\n5.Social advocacy"
	stepAnalystText, linkStr, err = AiService.requestSerperOfStep(uid, req, bodyStr, targetStr, 4)
	if err != nil {
		return "", "", err
	}
	analystText += "\n***\n" + stepAnalystText
	informationSource += linkStr
	return
}

// gen User Info content
func (AiService *AiService) genUserContent(uid uint, templateName string) (content string) {
	user := system.SysUser{}
	global.GVA_DB.Where("id = ?", uid).First(&user)

	if templateName == "" {
		if user.EmailSignature != "" {
			content += fmt.Sprintf("My Email Signature is:%v \n", user.EmailSignature)
		} else {
			content += fmt.Sprintf("My Name is:%v \n", user.NickName)
		}
	}

	if user.Education != "" {
		content += fmt.Sprintf("My Education info is:%v \n", user.Education)
	}
	if user.WorkExperience != "" {
		content += fmt.Sprintf("My Work Experience info is:%v \n", user.WorkExperience)
	}
	if user.Family != "" {
		content += fmt.Sprintf("My Family info is:%v \n", user.Family)
	}
	if user.Hobbies != "" {
		content += fmt.Sprintf("My Hobbies info is:%v \n", user.Hobbies)
	}
	if user.Other != "" {
		content += fmt.Sprintf("and My Other info is:%v \n", user.Other)
	}
	return
}

// Refine with OpenAI
// Not used curently
func (AiService *AiService) refineWithOpenAI(uid uint, req adminReq.PPLXParams, text string) (refinedText string, err error) {
	prompt := fmt.Sprintf("The following information is what I found about the company %v and its founders or owners. However, it may include information from other companies with similar names. Please carefully analyze and organize this information, retaining as much detailed information as possible while excluding irrelevant and mixed data. \n %v", req.CompanyName, text)
	respJson, err := AiService.requestOpenAI(uid, "gpt-4", prompt, "")
	if err != nil {
		return
	}
	refinedText = respJson.Get("choices.0.message.content").String()
	return
}
