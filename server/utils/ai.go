package utils

import "github.com/flipped-aurora/gin-vue-admin/server/model/admin"

func MergeMaps(maps ...map[string]admin.SerperOrganic) map[string]admin.SerperOrganic {
	result := make(map[string]admin.SerperOrganic)

	for _, map1 := range maps {
		for k, v := range map1 {
			result[k] = v
		}

	}
	return result
}
