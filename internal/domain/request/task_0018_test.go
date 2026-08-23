package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0018(t *testing.T) {
 r:=request.Request{ID:"0018",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 包装任务 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("红芸豆 包装任务 changed state version=%d",r.Version) }
}
