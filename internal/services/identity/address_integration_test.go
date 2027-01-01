package identity

import (
	"context"
	"testing"

	pb "github.com/lWoHvYe/gin-kratos-gorm/api/v2/gen/mall/v1"
)

func TestAddressOwnershipAndDefaultPromotion(t *testing.T) {
	db := identityTestDB(t)
	svc := identityService(t, db)
	ctx := context.Background()
	reg, err := svc.Register(ctx, &pb.RegisterRequest{Username: "addr-user", Password: "password123", Nickname: "u"})
	if err != nil {
		t.Fatal(err)
	}
	uid := reg.GetUser().GetId()
	other, err := svc.Register(ctx, &pb.RegisterRequest{Username: "addr-other", Password: "password123", Nickname: "o"})
	if err != nil {
		t.Fatal(err)
	}
	otherID := other.GetUser().GetId()
	a1, err := svc.CreateAddress(ctx, &pb.CreateAddressRequest{Address: &pb.Address{UserId: uid, Receiver: "A", Detail: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	a2, err := svc.CreateAddress(ctx, &pb.CreateAddressRequest{Address: &pb.Address{UserId: uid, Receiver: "B", Detail: "2"}})
	if err != nil {
		t.Fatal(err)
	}
	otherAddr, err := svc.CreateAddress(ctx, &pb.CreateAddressRequest{Address: &pb.Address{UserId: otherID, Receiver: "O", Detail: "9"}})
	if err != nil {
		t.Fatal(err)
	}
	list, err := svc.ListAddresses(ctx, &pb.GetUserRequest{UserId: uid})
	if err != nil || len(list.GetAddresses()) != 2 {
		t.Fatalf("list = %+v/%v", list, err)
	}
	if _, err := svc.UpdateAddress(ctx, &pb.UpdateAddressRequest{Address: &pb.Address{Id: otherAddr.GetId(), UserId: uid, Receiver: "X", Detail: "X"}}); err == nil {
		t.Fatal("cross-user update must fail")
	}
	if _, err := svc.DeleteAddress(ctx, &pb.DeleteAddressRequest{UserId: uid, AddressId: otherAddr.GetId()}); err == nil {
		t.Fatal("cross-user delete must fail")
	}
	if _, err := svc.SetDefaultAddress(ctx, &pb.SetDefaultAddressRequest{UserId: uid, AddressId: a2.GetId()}); err != nil {
		t.Fatal(err)
	}
	list, err = svc.ListAddresses(ctx, &pb.GetUserRequest{UserId: uid})
	if err != nil || !list.GetAddresses()[0].GetIsDefault() || list.GetAddresses()[0].GetId() != a2.GetId() {
		t.Fatalf("default = %+v/%v", list, err)
	}
	if _, err := svc.DeleteAddress(ctx, &pb.DeleteAddressRequest{UserId: uid, AddressId: a2.GetId()}); err != nil {
		t.Fatal(err)
	}
	list, err = svc.ListAddresses(ctx, &pb.GetUserRequest{UserId: uid})
	if err != nil || len(list.GetAddresses()) != 1 || list.GetAddresses()[0].GetId() != a1.GetId() || !list.GetAddresses()[0].GetIsDefault() {
		t.Fatalf("promote = %+v/%v", list, err)
	}
}
