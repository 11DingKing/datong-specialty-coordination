package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0023(t *testing.T) {
 r:=request.Request{ID:"0023",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 仓单释放 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("醋制品 仓单释放 changed state version=%d",r.Version) }
}
