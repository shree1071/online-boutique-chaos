// SPDX-License-Identifier: Apache-2.0
package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	pb "github.com/GoogleCloudPlatform/microservices-demo/src/frontend/genproto"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// Check both degraded browsing and a populated cart.
func TestHomepageCartOutage(t *testing.T) {
	for _, outage := range []bool{true, false} {
		converted := false
		rpc := func(_ context.Context, _ string, _ any, reply any, _ *grpc.ClientConn, _ grpc.UnaryInvoker, _ ...grpc.CallOption) error {
			switch v := reply.(type) {
			case *pb.GetSupportedCurrenciesResponse:
				v.CurrencyCodes = []string{"USD", "EUR"}
			case *pb.ListProductsResponse:
				v.Products = []*pb.Product{{Id: "abc", Name: "Example shirt", PriceUsd: &pb.Money{CurrencyCode: "USD", Units: 17}}}
			case *pb.Cart:
				if outage {
					return status.Error(codes.Unavailable, "cart offline")
				}
				v.Items = []*pb.CartItem{{ProductId: "abc", Quantity: 2}}
			case *pb.Money:
				converted = true
				v.CurrencyCode = "EUR"
				v.Units = 14
			default:
				return status.Error(codes.Unavailable, "optional dependency offline")
			}
			return nil
		}
		conn, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithUnaryInterceptor(rpc))
		if err != nil {
			t.Fatal(err)
		}
		fe := &frontendServer{currencySvcConn: conn, productCatalogSvcConn: conn, cartSvcConn: conn, adSvcConn: conn}
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.AddCookie(&http.Cookie{Name: cookieCurrency, Value: "EUR"})
		req = req.WithContext(context.WithValue(req.Context(), ctxKeyLog{}, logrus.New()))
		w := httptest.NewRecorder()
		fe.homeHandler(w, req)
		conn.Close()
		html := w.Body.String()
		warning := strings.Contains(html, "Cart temporarily unavailable")
		badge := strings.Contains(html, `class="cart-size-circle">2</span>`)
		if w.Code != 200 || !strings.Contains(html, "Example shirt") || !strings.Contains(html, "€14.00") || !converted || warning != outage || badge == outage {
			t.Fatalf("outage=%v HTTP %d warning=%v count=%v", outage, w.Code, warning, badge)
		}
	}
}
