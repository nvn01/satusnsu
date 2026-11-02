package manualup

import "sort"

type upPermission struct {
	LabRead, LabInput, LabReview, GlobalReview bool
	Directorates                               []string
}

func upPermissions(roles []string) upPermission {
	p := upPermission{Directorates: []string{}}
	dirs := map[string]bool{}
	for _, role := range roles {
		switch role {
		case "up_pic":
			p.LabRead = true
			p.LabInput = true
		case "lab_staff", "lab_executor":
			p.LabRead = true
		case "lab_supervisor", "lab_head":
			p.LabRead = true
			p.LabReview = true
		case "akip_reviewer":
			p.GlobalReview = true
			dirs["SNSU_MRB"], dirs["SNSU_TK"] = true, true
		case "akip_operator", "snsu_deputy":
			dirs["SNSU_MRB"], dirs["SNSU_TK"] = true, true
		case "snsu_mrb_director", "director_viewer":
			dirs["SNSU_MRB"] = true
		case "snsu_tk_director", "snsu_tk_viewer":
			dirs["SNSU_TK"] = true
		}
	}
	for d := range dirs {
		p.Directorates = append(p.Directorates, d)
	}
	sort.Strings(p.Directorates)
	return p
}

func isIndependentReview(reviewer, author string) bool {
	return reviewer != "" && author != "" && reviewer != author
}
