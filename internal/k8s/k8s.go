package k8s

type Rule struct {
	Verbs     []string `json:"verbs"`
	Resources []string `json:"resources"`
}

func Dangerous(rules []Rule) []string {
	var out []string
	for _, r := range rules {
		for _, v := range r.Verbs {
			for _, res := range r.Resources {
				if (v == "*" || v == "delete" || v == "create") && (res == "secrets" || res == "*" || res == "pods/exec") {
					out = append(out, v+" "+res)
				}
			}
		}
	}
	return out
}
