package api

// imageExts is the list of accepted image extensions for uploads.
var imageExts = []string{".jpg", ".jpeg", ".png", ".gif"}

// isAllowedExt checks whether ext is in the allowed list.
func isAllowedExt(ext string, allowed []string) bool {
	for _, a := range allowed {
		if a == ext {
			return true
		}
	}
	return false
}
