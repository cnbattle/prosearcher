package ws

import (
	"github.com/flipped-aurora/ws/core/biz"
	"github.com/flipped-aurora/ws/core/data"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"nhooyr.io/websocket"
)

type wsPlugin struct {
	logger               *zap.Logger                       // Logger for outputting logs
	manageBuf            int64                             // Buffer size
	registeredMsgHandler map[int32]func(biz.IMessage) bool // Handlers for message processing
	checkMap             map[string]biz.CheckFunc          // User verification map

	admin     biz.IManage
	adminCase *biz.AdminCase
}

// DefaultRegisteredMsgHandler returns a map of message handlers.
func DefaultRegisteredMsgHandler(admin biz.IManage, logger *zap.Logger) map[int32]func(msg biz.IMessage) bool {
	return map[int32]func(msg biz.IMessage) bool{
		1: func(msg biz.IMessage) bool {
			// Find the registered client in admin
			client, ok := admin.FindClient(msg.GetTo())
			if !ok {
				logger.Info("Client not found")
				return false
			}
			return client.SendMes(msg)
		},
	}
}

// DefaultCheckMap returns a map of check functions for user verification.
func DefaultCheckMap() map[string]biz.CheckFunc {
	return map[string]biz.CheckFunc{
		"gva_ws": func(c interface{}) (string, bool) {
			// Assert that it is a *gin.Context
			cc, ok := c.(*gin.Context)
			if !ok {
				return "", false
			}
			token := cc.Query("jwt")
			// JWT can be carried
			if len(token) == 0 {
				return "", false
			}
			// Parse jwt...

			return token, true
		},
	}
}

// Register registers the WebSocket routes with the given router group.
func (w *wsPlugin) Register(g *gin.RouterGroup) {
	// 'gva_ws' is the identity verification function
	g.GET("/ws", w.adminCase.HandlerWS("gva_ws", &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	}))
	g.POST("/sendMsg", w.adminCase.SendMsg("gva_ws"))
}

// RouterPath returns the path for routing.
func (w *wsPlugin) RouterPath() string {
	return "gva_ws"
}

// GenerateWs creates a new wsPlugin with the given logger, buffer size, and check map.
func GenerateWs(logger *zap.Logger, manageBuf int64, checkMap map[string]biz.CheckFunc) *wsPlugin {
	m := data.NewManage(manageBuf)
	t := data.NewTopic()
	h := data.NewHandle()
	admin := data.NewAdmin(m, t, h, logger)
	for s, checkFunc := range checkMap {
		admin.AddCheckFunc(s, checkFunc)
	}
	registeredMsgHandler := DefaultRegisteredMsgHandler(admin, logger)

	for key, handler := range registeredMsgHandler {
		admin.RegisteredMsgHandler(key, handler)
	}
	return &wsPlugin{
		logger: logger, manageBuf: manageBuf,
		registeredMsgHandler: registeredMsgHandler, checkMap: checkMap, admin: admin, adminCase: biz.NewAdmin(admin),
	}
}
