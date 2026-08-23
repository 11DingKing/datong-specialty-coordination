package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0025(t *testing.T) {
 r:=request.Request{ID:"0025",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 加工领料 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("干果 加工领料 changed state version=%d",r.Version) }
}
