package services

func DefaultResumeContent() map[string]interface{} {
    return map[string]interface{}{
        "basic": map[string]interface{}{
            "name":            "简小历",
            "gender":          "男",
            "age":             "20",
            "experienceYears": "经验",
            "educationLevel":  "本科",
            "phone":           "13366668888",
            "email":           "user@jianliben.com",
            "role":            "意向岗位",
            "status":          "未在职，目前正在找工作",
            "avatar":          "",
        },
        "intention": map[string]interface{}{
            "position": "XX岗位",
            "salary":   "10K ~ 11K",
            "city":     "深圳市",
            "jobType":  "全职",
        },
        "education": []map[string]interface{}{
            {
                "period":      []string{"2014/09", "2017/06"},
                "school":      "XX大学",
                "degree":      "XX学历",
                "major":       "XX专业",
                "courses":     "主修课程：尽量填写和意向岗位相关的主修课程",
                "ranking":     "成绩排名：成绩优异的话可在这里填写成绩排名及GPA信息",
                "achievements": []string{},
                "certificates": []string{},
            },
        },
        "experience": []map[string]interface{}{
            {
                "period":      []string{"2017/03", "2018/03"},
                "company":     "XX公司",
                "title":       "XX岗位",
                "intro":       "公司介绍：如有必要，这里可对公司做简单的介绍",
                "responsibilities": "你负责了什么事情，运用了哪些工具和方法，取得了什么成果，分条陈列",
            },
        },
        "internships": []map[string]interface{}{
            {
                "period":      []string{"2016/03", "2017/03"},
                "company":     "XX公司或XX实践",
                "title":       "XX岗位或XX角色",
                "responsibilities": "应届生可填写校内外的实践经历，说明你做了什么、用了哪些工具方法、取得什么成果",
            },
        },
        "projects": []map[string]interface{}{
            {
                "period":      []string{"2016/03", "2017/03"},
                "name":        "XX项目",
                "role":        "XX角色",
                "description": "项目介绍：如有必要，这里可对项目做简单的介绍",
                "responsibilities": "你负责了什么事情，运用了哪些工具和方法，取得了什么成果，分条陈列",
            },
        },
        "skills": []string{
            "能熟练使用XX工具做XX工作",
            "有XX技能实践经验，能完成XX工作",
            "取得XX证书，能熟练处理XX工作",
        },
        "selfEvaluation": []string{
            "个人技能、知识描述",
            "个人能力、特长描述",
            "个人性格、特点描述",
        },
        "links": []string{},
    }
}
