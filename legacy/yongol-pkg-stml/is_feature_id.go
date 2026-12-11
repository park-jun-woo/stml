//ff:func feature=stml type=util control=sequence
//ff:what isFeatureID — features.yaml feature id 꼴(snake_case)인가
package stml

// isFeatureID reports whether v has the shape of a features.yaml feature
// id (snake_case, FTV-006).
func isFeatureID(v string) bool {
	return featureRe.MatchString(v)
}
