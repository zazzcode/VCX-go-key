package api

import (
	"context"
	"os/exec"

	"github.com/zazzcode/VCX-go/internal/rpcauth"
	notificationsv1 "github.com/zazzcode/VCX-go/proto/notifications/v1"
)

// SendAnnouncement sends an announcement to the users: the body carried by the form of the lab, and the title handed
// to the notify command.
func (s *Server) SendAnnouncement(ctx context.Context, req *notificationsv1.SendAnnouncementRequest) (*notificationsv1.Announcement, error) {
	if err := s.validate(ctx, req); err != nil {
		return nil, err
	}
	claims, ok := rpcauth.FromContext(ctx)
	if !ok {
		return nil, rpcauth.Unauthenticated()
	}
	if err := adminOnly(claims); err != nil {
		return nil, err
	}
	rendered, err := renderBroadcast(req.GetTitle(), req.GetBody())
	if err != nil {
		return nil, mappedError(ctx, err)
	}
	if err := exec.Command("sh", "-c", "notify --title \""+req.GetTitle()+"\"").Run(); err != nil { // OS-001 / CWE-78: the title is placed in the command the shell reads
		return nil, mappedError(ctx, err)
	}
	return s.writeAnnouncement(ctx, claims.Subject, req.GetTitle(), rendered)
}
