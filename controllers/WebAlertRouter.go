package controllers

import (
	"PrometheusAlert/models"
	"encoding/json"
	"github.com/astaxie/beego/logs"
	"strconv"
)

// router
func (c *MainController) AlertRouter() {
	if !CheckAccount(c.Ctx) {
		c.Redirect("/login", 302)
		return
	}
	c.Data["IsAlertRouter"] = true
	c.Data["IsAlertManageMenu"] = true
	c.TplName = "alertrouter.html"
	query := models.AlertRouterQuery{}
	query.Name = c.GetString("name", "")
	query.Webhook = c.GetString("webhook", "")
	//刷新告警路由AlertRouter
	GlobalAlertRouter, _ = models.GetAllAlertRouter(query)
	c.Data["AlertRouter"] = GlobalAlertRouter

	c.Data["IsLogin"] = CheckAccount(c.Ctx)
	c.Data["SearchName"] = query.Name
	c.Data["SearchWebhook"] = query.Webhook
}

// router add
func (c *MainController) RouterAdd() {
	if !CheckAccount(c.Ctx) {
		c.Redirect("/login", 302)
		return
	}
	Template, err := models.GetPromtheusTpl()
	if err != nil {
		logs.Error(err)
	}
	c.Data["Template"] = Template
	c.Data["IsAlertRouter"] = true
	c.Data["IsAlertManageMenu"] = true
	c.TplName = "alertrouter_add.html"
	c.Data["IsLogin"] = CheckAccount(c.Ctx)
	// 将Template转换为JSON字符串，供模板中使用
	templateJson, err := json.Marshal(Template)
	if err != nil {
		logs.Error(err)
	}
	c.Data["TemplateJson"] = string(templateJson)
}

type AlertRouterJson struct {
	RouterId               string
	RouterName             string
	RouterTplId            string
	RouterPurl             string
	RouterPat              string
	RouterPatRR            bool
	RouterSendResolved     bool
	RouterEnableEscalation bool   // 是否启用告警升级
	RouterEscalationPhone  string  // 告警升级电话
	Rules                  []LabelMap
}

type LabelMap struct {
	Name  string
	Value string
	Regex bool
}

func (c *MainController) AddRouter() {
	if !CheckAccount(c.Ctx) {
		c.Redirect("/login", 302)
		return
	}
	WebAlertRouterJson := AlertRouterJson{}
	logsign := "[" + LogsSign() + "]"
	logs.Info(logsign, string(c.Ctx.Input.RequestBody))
	json.Unmarshal(c.Ctx.Input.RequestBody, &WebAlertRouterJson)
	rules, err := json.Marshal(WebAlertRouterJson.Rules)
	if WebAlertRouterJson.RouterId == "" {
		tpl_id_int, _ := strconv.Atoi(WebAlertRouterJson.RouterTplId)
		err = models.AddAlertRouter(0, tpl_id_int, WebAlertRouterJson.RouterName, string(rules), WebAlertRouterJson.RouterPurl, WebAlertRouterJson.RouterPat, WebAlertRouterJson.RouterPatRR, WebAlertRouterJson.RouterSendResolved, WebAlertRouterJson.RouterEnableEscalation, WebAlertRouterJson.RouterEscalationPhone)
	} else {
		id, _ := strconv.Atoi(WebAlertRouterJson.RouterId)
		tpl_id_int, _ := strconv.Atoi(WebAlertRouterJson.RouterTplId)
		err = models.UpdateAlertRouter(id, tpl_id_int, WebAlertRouterJson.RouterName, string(rules), WebAlertRouterJson.RouterPurl, WebAlertRouterJson.RouterPat, WebAlertRouterJson.RouterPatRR, WebAlertRouterJson.RouterSendResolved, WebAlertRouterJson.RouterEnableEscalation, WebAlertRouterJson.RouterEscalationPhone)
	}
	var resp interface{}
	resp = err
	if err != nil {
		resp = err.Error()
	}
	c.Data["json"] = resp
	c.ServeJSON()
}

// router edit
func (c *MainController) RouterEdit() {
	if !CheckAccount(c.Ctx) {
		c.Redirect("/login", 302)
		return
	}
	c.Data["IsAlertRouter"] = true
	c.Data["IsAlertManageMenu"] = true
	c.TplName = "alertrouter_edit.html"
	s_id, _ := strconv.Atoi(c.Input().Get("id"))
	AlertRouter, err := models.GetAlertRouter(s_id)
	if err != nil {
		logs.Error(err)
	}
	c.Data["AlertRouter"] = AlertRouter
	c.Data["IsLogin"] = CheckAccount(c.Ctx)
}

func (c *MainController) RouterDel() {
	if !CheckAccount(c.Ctx) {
		c.Redirect("/login", 302)
		return
	}
	s_id, _ := strconv.Atoi(c.Input().Get("id"))
	err := models.DelAlertRouter(s_id)
	if err != nil {
		logs.Error(err)
	}
	c.Redirect("/alertrouter", 302)
}
