package bridge

import (
	"crypto/subtle"
	"errors"
	"log"
	"net/http"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// EventHandler is POST /internal/judge/event: one DMOJ packet per request,
// sent by a claoj-judge agent with Basic auth (judge name / judge key).
// It lives outside /api/ so the public nginx/ingress never routes to it.
func EventHandler(c *gin.Context) {
	judge, status := authenticateJudge(c.Request)
	if judge == nil {
		c.AbortWithStatus(status)
		return
	}

	var pkt Packet
	if err := c.ShouldBindJSON(&pkt); err != nil {
		c.AbortWithStatus(http.StatusBadRequest)
		return
	}

	// The handshake (judge-runtimes) is the one packet that says "this judge is
	// here for the first time"; the status beat folds last_ip into its own
	// update so a beat stays a single UPDATE.
	if pkt.Name() == "judge-runtimes" {
		if err := RecordLastIP(judge.ID, c.ClientIP()); err != nil {
			log.Printf("bridge: %s from %q: record last_ip: %v", pkt.Name(), judge.Name, err)
		}
	}
	// Handshake and the 30 s status beat keep this judge's row online.
	if pkt.Name() == "judge-runtimes" || pkt.Name() == "judge-status" {
		if err := jobs.MarkJudgeAlive(judge.ID); err != nil {
			log.Printf("bridge: %s from %q: mark alive: %v", pkt.Name(), judge.Name, err)
		}
	}

	if err := HandleEvent(judge, pkt, c.ClientIP()); err != nil {
		if errors.Is(err, ErrBadPacket) {
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}
		log.Printf("bridge: %s from %q: %v", pkt.Name(), judge.Name, err)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}

// authenticateJudge returns the calling judge, or nil and the status to answer.
// A database that is down is 503, never 401: an agent quits on a 401, in the
// middle of a grade.
func authenticateJudge(r *http.Request) (*models.Judge, int) {
	name, key, ok := r.BasicAuth()
	if !ok || name == "" {
		return nil, http.StatusUnauthorized
	}
	var judge models.Judge
	if err := db.DB.Where("name = ?", name).First(&judge).Error; errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusUnauthorized
	} else if err != nil {
		log.Printf("bridge: look up judge %q: %v", name, err)
		return nil, http.StatusServiceUnavailable
	}
	// Disabled is an operator revocation: refuse writes and the online beat too.
	if subtle.ConstantTimeCompare([]byte(judge.AuthKey), []byte(key)) != 1 || judge.IsBlocked || judge.IsDisabled {
		return nil, http.StatusUnauthorized
	}
	return &judge, http.StatusOK
}

// QueuesHandler is GET /internal/judge/queues: the asynq queues this judge
// should read, highest priority first (jobs.JudgeQueues). Agents poll it, so
// an admin's change to the judge's routing takes effect without a restart.
func QueuesHandler(c *gin.Context) {
	judge, status := authenticateJudge(c.Request)
	if judge == nil {
		c.AbortWithStatus(status)
		return
	}
	queues, err := jobs.JudgeQueues(judge.ID)
	if err != nil {
		log.Printf("bridge: queues for %q: %v", judge.Name, err)
		c.AbortWithStatus(http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, gin.H{"queues": queues})
}
