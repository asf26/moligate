package router

import (
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetVideoRouter(router *gin.Engine) {
	videoSharedRouter := router.Group("/v1")
	videoSharedRouter.Use(middleware.RouteTag("relay"))
	videoSharedRouter.Use(middleware.TokenAuth())
	videoSharedRouter.Use(middleware.SystemPerformanceCheck())
	if !routeRegistered(router, http.MethodPost, "/v1/video/generations") {
		videoSharedRouter.POST(
			"/video/generations",
			middleware.PinTaskPluginEndpoint(),
			middleware.TaskPluginEndpointOnly(middleware.ModelRequestRateLimit()),
			middleware.PrepareTaskPluginEndpoint(),
			middleware.Distribute(),
			func(c *gin.Context) {
				controller.RelayTaskPluginEndpoint(c, controller.RelayTask)
			},
		)
	}

	legacyVideoRouter := router.Group("/v1")
	legacyVideoRouter.Use(middleware.RouteTag("relay"))
	legacyVideoRouter.Use(middleware.TokenAuth(), middleware.Distribute())
	{
		legacyVideoRouter.POST("/videos/media", controller.UploadStableVideoMedia)
		legacyVideoRouter.GET("/video/generations/:task_id", controller.RelayTaskFetch)
		legacyVideoRouter.POST("/videos/:video_id/remix", controller.RelayTask)
	}

	// Public read-only view of an uploaded reference. The upstream video workers
	// fetch references without any credential, so this route is intentionally
	// unauthenticated; the token is HMAC-signed with the owning account key.
	router.GET("/v1/videos/media/:token", controller.ServeVideoAccountMedia)

	// CTMOAI-compatible dedicated video-account routes. These do not use the
	// generic channel distributor or channel table.
	videoAccountRouter := router.Group("/v1")
	videoAccountRouter.Use(middleware.RouteTag("relay"))
	videoAccountRouter.Use(middleware.TokenOrUserAuth(), middleware.DisableCache())
	{
		if !routeRegistered(router, http.MethodPost, "/v1/videos") {
			videoAccountRouter.POST("/videos", middleware.VideoAccountDistribute(), controller.RelayTask)
		}
		if !routeRegistered(router, http.MethodGet, "/v1/videos/:task_id") {
			// 原生提交的插件任务在 /v1/videos/:id 上仍返回厂商自己的报文，
			// 其余任务走 OpenAI 视频对象。
			videoAccountRouter.GET("/videos/:task_id", defaultPluginDispatcher.handOffNativeTaskQuery, controller.RelayTaskFetch)
		}
	}
}
