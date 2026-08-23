package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0012(t *testing.T) {
 r:=request.Request{ID:"0012",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 批次领用 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("荞麦 批次领用 changed state version=%d",r.Version) }
}
