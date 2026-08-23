package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0003(t *testing.T) {
 r:=request.Request{ID:"0003",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 分拨申请 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("黑豆 分拨申请 changed state version=%d",r.Version) }
}
