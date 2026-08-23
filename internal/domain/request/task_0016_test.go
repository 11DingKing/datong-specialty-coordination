package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0016(t *testing.T) {
 r:=request.Request{ID:"0016",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 质检申请 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("胡麻 质检申请 changed state version=%d",r.Version) }
}
