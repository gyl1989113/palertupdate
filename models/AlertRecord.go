package models

import (
	"github.com/astaxie/beego/orm"
	"time"
)

type AlertRecord struct {
	Id          int64
	Alertname   string
	AlertLevel  string
	Labels      string
	Instance    string
	StartsAt    string
	EndsAt      string
	Summary     string
	Description string
	AlertStatus string
	CreatedTime time.Time
	UpdatedBy   string
	UpdatedTime time.Time
}

func GetAllRecord() ([]*AlertRecord, error) {
	o := orm.NewOrm()
	Record_all := make([]*AlertRecord, 0)
	qs := o.QueryTable("AlertRecord")
	_, err := qs.OrderBy("-id").All(&Record_all)
	return Record_all, err
}

func GetRecordExist(alertname, alertLevel, lables, instance, startsAt, endsAt, summary, description, alertStatus string) bool {
	o := orm.NewOrm()
	qs := o.QueryTable("AlertRecord")
	flag := qs.Filter("Alertname", alertname).Filter("AlertLevel", alertLevel).Filter("Labels", lables).Filter("Instance", instance).Filter("Summary", summary).Filter("Description", description).Filter("StartsAt", startsAt).Filter("EndsAt", endsAt).Filter("AlertStatus", alertStatus).Exist()
	return flag
}

func RecordClean() {
	o := orm.NewOrm()
	o.Raw("delete from alert_record").Exec()
}

func RecordCleanByTime(RecordLiveDay int) {
	o := orm.NewOrm()
	o.Raw("delete from alert_record where created_time < ?", time.Now().AddDate(0, 0, RecordLiveDay*-1)).Exec()
}

func AddAlertRecord(alertname, alertLevel, labels, instance, startsAt, endsAt, summary, description, alertStatus string) error {
	o := orm.NewOrm()
	var err error

	alertRecord := &AlertRecord{
		//Id: id,
		Alertname:   alertname,
		AlertLevel:  alertLevel,
		Labels:      labels,
		Instance:    instance,
		StartsAt:    startsAt,
		EndsAt:      endsAt,
		Summary:     summary,
		Description: description,
		AlertStatus: alertStatus,
		CreatedTime: time.Now(),
		UpdatedTime: time.Now(),
	}
	// 插入数据
	_, err = o.Insert(alertRecord)
	return err
}

// GetAlertRecordCountByRouter 获取指定路由关联的告警记录数量
// 用于检测告警是否连续出现多次
func GetAlertRecordCountByRouter(routerId int, alertname, alertLevel, labels, instance string, countThreshold int) (int64, error) {
	o := orm.NewOrm()
	qs := o.QueryTable("AlertRecord")
	qs = qs.Filter("Alertname", alertname)
	
	if alertLevel != "" {
		qs = qs.Filter("AlertLevel", alertLevel)
	}
	if labels != "" {
		qs = qs.Filter("Labels", labels)
	}
	if instance != "" {
		qs = qs.Filter("Instance", instance)
	}
	
	// 按创建时间降序排列，获取最近的记录
	qs = qs.OrderBy("-created_time")
	
	// 查询总数
	count, err := qs.Count()
	return count, err
}

// CheckAlertEscalation 检查是否需要告警升级
// 返回 true 表示需要升级（连续出现 countThreshold 次）
func CheckAlertEscalation(routerId int, alertname, alertLevel, labels, instance string, countThreshold int) bool {
	o := orm.NewOrm()
	qs := o.QueryTable("AlertRecord")
	qs = qs.Filter("Alertname", alertname)
	
	if alertLevel != "" {
		qs = qs.Filter("AlertLevel", alertLevel)
	}
	if labels != "" {
		qs = qs.Filter("Labels", labels)
	}
	if instance != "" {
		qs = qs.Filter("Instance", instance)
	}
	
	// 按创建时间降序排列，获取最近的记录
	qs = qs.OrderBy("-created_time")
	
	// 只获取最近的 countThreshold 条记录
	records := make([]*AlertRecord, 0)
	_, err := qs.Limit(countThreshold).All(&records)
	if err != nil || len(records) < countThreshold {
		return false
	}
	
	// 如果记录数达到阈值，说明需要升级
	return len(records) >= countThreshold
}
