package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0005(t *testing.T) {
 r:=request.Request{ID:"0005",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 仓储调拨 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("黄芪 仓储调拨 changed state version=%d",r.Version) }
}
