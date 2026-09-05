package judge

// Rule 描述某算法码对应的二判规则。
type Rule struct {
	TargetClass []int
	Content     string
	BigCompare  bool // true: 区域内目标数 > 阈值算违规；false: < 阈值算违规
}

// defaultRules 移植自 mims WsMessageHandle 的 switch 分支。
// 算法码与 ai-server config.server.json 的 algorithmMapping 值（jobType->算法码）对应。
var defaultRules = map[string]Rule{
	"invade":     {TargetClass: []int{0}, Content: "警戒区内有人闯入！", BigCompare: true},
	"border":     {TargetClass: []int{0, 1, 2, 3, 4}, Content: "警戒区内有人闯入！", BigCompare: true},
	"safehat":    {TargetClass: []int{0}, Content: "安全帽工服异常！", BigCompare: true},
	"block":      {TargetClass: []int{0}, Content: "大块煤数量：", BigCompare: true},
	"sprag":      {TargetClass: []int{0}, Content: "护帮数量：", BigCompare: true},
	"sprag_fold": {TargetClass: []int{0}, Content: "护帮数量：", BigCompare: true},
	"belt":       {TargetClass: []int{0}, Content: "有人闯入，请马上停止皮带！", BigCompare: true},
	"impurity":   {TargetClass: []int{0}, Content: "有异物石块！", BigCompare: true},
	"chain":      {TargetClass: []int{0}, Content: "刮板机拉斜，请停机！", BigCompare: true},
}

// RuleForAlgCode 返回算法码对应的二判规则，未知算法码返回 false。
func RuleForAlgCode(algCode string) (Rule, bool) {
	r, ok := defaultRules[algCode]
	return r, ok
}
