package handler

import (
	"net/http"

	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/message"
	"github.com/HappyNaCl/tpa-web/backend/services/common/genproto/users"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type MessageHandler struct {
	messageService message.MessageServiceClient	
	userService users.UserServiceClient
}


type CreatePrivateChatroomRequest struct {
	Name 	  	 string   `json:"name"`
	Participants []string `json:"participants" binding:"required"`
}

func NewMessageHandler(ms, us *grpc.ClientConn) *MessageHandler {
	return &MessageHandler{
		messageService: message.NewMessageServiceClient(ms),
		userService: users.NewUserServiceClient(us),
	}
}

func (h *MessageHandler) CreateChatroom(c *gin.Context) {
	username := c.GetString("username")

	var req CreatePrivateChatroomRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	var chatroom *message.Chatroom

	if len(req.Participants) == 1 {
		participant := req.Participants[0]

		zap.L().Sugar().Infof(participant)
		if participant == username {
			c.JSON(400, gin.H{"error": "You cannot create a chatroom with yourself"})
			return
		}
	
		exist, err := h.userService.IsUserExists(c, &users.IsUserExistsRequest{
			Username: participant,
		})
	
		if err != nil || !exist.Exists {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
	
		res, err := h.messageService.CreatePrivateChatroom(c, &message.CreatePrivateChatroomRequest{
			Username:    username,
			Participant: participant,
		})

		chatroom = res.Chatroom
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		} 
	} else {
		req.Participants = append(req.Participants, username)
		for _, participant := range req.Participants {
			exists, err := h.userService.IsUserExists(c, &users.IsUserExistsRequest{
				Username: participant,
			})
			if err != nil {
				c.JSON(500, gin.H{"error": err.Error()})
				return
			}

			if !exists.Exists {
				c.JSON(400, gin.H{"error": "Participant " + participant + " does not exist"})
				return
			}
		}
		
		res, err := h.messageService.CreateChatroom(c, &message.CreateChatroomRequest{
			Name:          		 req.Name,
			ParticipantUsername: req.Participants,
		})

		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		chatroom = res.Chatroom
	}

	c.JSON(200, gin.H{"message": "success", "data": chatroom})
}

func (h* MessageHandler) GetChatroomsByUser(c *gin.Context){
	username := c.GetString("username")
	chatrooms, err := h.messageService.GetChatroomByUser(c, &message.GetChatroomByUserRequest{
		Username: username,
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	for _, chatroom := range chatrooms.Chatrooms {
		zap.L().Sugar().Infof("%v", chatroom)
		if chatroom.IsPrivate {
			if chatroom.Participants[0].Username == username {
				zap.L().Sugar().Infof(chatroom.Participants[1].Username)	
				res, err := h.userService.GetProfileByUsername(c, &users.GetProfileByUsernameRequest{
					Username: chatroom.Participants[1].Username,
				})

				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}

				chatroom.Picture = res.AvatarUrl
				chatroom.Name = res.Name
			}else {
				zap.L().Sugar().Infof(chatroom.Participants[0].Username)	
				res, err := h.userService.GetProfileByUsername(c, &users.GetProfileByUsernameRequest{
					Username: chatroom.Participants[0].Username,
				})

				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}

				chatroom.Picture = res.AvatarUrl
				chatroom.Name = res.Name
			}
		}
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "success", "data": chatrooms.Chatrooms})
}

func (h *MessageHandler) GetChatByChatroom(c *gin.Context) {
	chatroomId := c.Param("chatroomId")
	username := c.GetString("username")
	if chatroomId == "" {
		c.JSON(400, gin.H{"error": "chatroomId is required"})
		return
	}

	res, err := h.messageService.GetChatByChatroom(c, &message.GetChatByChatroomRequest{
		ChatroomId: chatroomId,
		Username:  username,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	_, err = h.messageService.UpdateChatHistory(c, &message.UpdateChatHistoryRequest{
		ChatroomId: chatroomId,
		Username:   c.GetString("username"),
	})
	
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "success", "data": gin.H{
		"chatroom": res.Chatroom,
	}})
}

func (h* MessageHandler) DeleteChatHistory(c *gin.Context) {
	chatroomId := c.Param("chatroomId")
	if chatroomId == "" {
		c.JSON(400, gin.H{"error": "chatroomId is required"})
		return
	}

	username := c.GetString("username")

	res, err := h.messageService.DeleteChatHistory(c, &message.DeleteChatHistoryRequest{
		ChatroomId: chatroomId,
		Username: username,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(200, gin.H{"message": "success", "data": res})
}

func (h* MessageHandler) SearchChatroom(c *gin.Context) {
	query := c.Query("query")
	username := c.GetString("username")
	if query == "" {
		c.JSON(400, gin.H{"error": "query is required"})
		return
	}

	res, err := h.messageService.SearchChatroom(c, &message.SearchChatroomRequest{
		Query:    query,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	for _, chatroom := range res.Chatrooms {
		zap.L().Sugar().Infof("%v", chatroom)
		if chatroom.IsPrivate {
			if chatroom.Participants[0].Username == username {
				zap.L().Sugar().Infof(chatroom.Participants[1].Username)	
				res, err := h.userService.GetProfileByUsername(c, &users.GetProfileByUsernameRequest{
					Username: chatroom.Participants[1].Username,
				})

				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}

				chatroom.Picture = res.AvatarUrl
				chatroom.Name = res.Name
			}else {
				zap.L().Sugar().Infof(chatroom.Participants[0].Username)	
				res, err := h.userService.GetProfileByUsername(c, &users.GetProfileByUsernameRequest{
					Username: chatroom.Participants[0].Username,
				})

				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}

				chatroom.Picture = res.AvatarUrl
				chatroom.Name = res.Name
			}
		}
	}

	c.JSON(200, gin.H{"message": "success", "data": res.Chatrooms})
}