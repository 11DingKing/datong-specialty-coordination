package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0009(t *testing.T) {
 r:=request.Request{ID:"0009",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 供货申请 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("沙棘 供货申请 changed state version=%d",r.Version) }
}
