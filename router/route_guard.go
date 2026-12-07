package router

import "github.com/gin-gonic/gin"

// routeRegistered reports whether the engine already serves method+path.
// Host routes and plugin protocol routes overlap on the OpenAI video paths;
// registering the same path twice makes gin panic, so each side checks first
// and the first registration wins.
func routeRegistered(engine *gin.Engine, method, path string) bool {
	for _, route := range engine.Routes() {
		if route.Method == method && route.Path == path {
			return true
		}
	}
	return false
}
