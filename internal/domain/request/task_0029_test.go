package request_test
import (
 "testing"
 "github.com/11DingKing/datong-specialty-coordination/internal/domain/request"
)
func TestCorruptRequestState0029(t *testing.T) {
 r:=request.Request{ID:"0029",Status:request.Submitted,Version:9}
 if err:=r.Transition(request.Received); err==nil { t.Fatal("invalid 批次取消 accepted") }
 if r.Status!=request.Submitted || r.Version!=9 { t.Fatalf("谷物粉 批次取消 changed state version=%d",r.Version) }
}
