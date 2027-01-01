package identity

import (
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func TestIdentityMethodPolicy(t *testing.T) {
	for _, m := range []string{"Register", "Login", "Refresh", "Logout"} {
		if !publicIdentityMethod(m) {
			t.Fatalf("%s must be public", m)
		}
	}
	for _, m := range []string{"ListUsers", "SetUserStatus"} {
		if !adminIdentityMethod(m) {
			t.Fatalf("%s must require admin", m)
		}
	}
	if publicIdentityMethod("GetUser") || adminIdentityMethod("GetUser") {
		t.Fatal("GetUser must be protected but not admin-only")
	}
}

func TestIdentityRequestUserID(t *testing.T) {
	cases := []struct {
		req  any
		want int64
		ok   bool
	}{
		{&pb.GetUserRequest{UserId: 7}, 7, true},
		{&pb.CreateAddressRequest{Address: &pb.Address{UserId: 8}}, 8, true},
		{&pb.DeleteAddressRequest{UserId: 9}, 9, true},
		{&pb.SetDefaultAddressRequest{UserId: 10}, 10, true},
		{&pb.LoginRequest{}, 0, false},
	}
	for _, tc := range cases {
		got, ok := requestUserID(tc.req)
		if got != tc.want || ok != tc.ok {
			t.Fatalf("requestUserID(%T) = %d/%v, want %d/%v", tc.req, got, ok, tc.want, tc.ok)
		}
	}
}
