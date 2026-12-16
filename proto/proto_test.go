// Package proto_test holds the proto module's one test: the generated code registers the files, the messages and the
// services the architecture names, under the import paths it draws.
package proto_test

import (
	"testing"

	_ "github.com/zazzcode/VCX-go/proto/accounts/v1"
	_ "github.com/zazzcode/VCX-go/proto/common/v1"
	_ "github.com/zazzcode/VCX-go/proto/notifications/v1"
	_ "github.com/zazzcode/VCX-go/proto/trading/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// what each file holds, as service-communication section 5 draws it: the file, its service and its RPCs, or its messages.
var holds = map[string]struct {
	service  string
	methods  []string
	messages []string
}{
	"common/v1/decimal.proto":              {messages: []string{"Decimal"}},
	"common/v1/json.proto":                 {messages: []string{"Json"}},
	"common/v1/error.proto":                {messages: []string{"ErrorDetail"}},
	"common/v1/page.proto":                 {messages: []string{"Page"}},
	"common/v1/lab.proto":                  {service: "Lab", methods: []string{"Health", "Reset"}},
	"accounts/v1/accounts.proto":           {service: "Accounts", methods: []string{"CurrentUser", "GetUser"}, messages: []string{"User"}},
	"trading/v1/trading.proto":             {service: "Trading", methods: []string{"ListMarkets"}, messages: []string{"Market"}},
	"notifications/v1/notifications.proto": {service: "Notifications", methods: []string{"ListAnnouncements"}, messages: []string{"Announcement"}},
}

func TestGeneratedCodeRegistersWhatTheArchitectureNames(t *testing.T) {
	for path, want := range holds {
		file, err := protoregistry.GlobalFiles.FindFileByPath(path)
		if err != nil {
			t.Errorf("%s is not registered: %v", path, err)
			continue
		}
		if want.service != "" {
			service := file.Services().ByName(protoreflect.Name(want.service))
			if service == nil {
				t.Errorf("%s registers no service %s", path, want.service)
				continue
			}
			for _, method := range want.methods {
				if service.Methods().ByName(protoreflect.Name(method)) == nil {
					t.Errorf("%s: the service %s has no method %s", path, want.service, method)
				}
			}
		}
		for _, name := range want.messages {
			if file.Messages().ByName(protoreflect.Name(name)) == nil {
				t.Errorf("%s registers no message %s", path, name)
			}
		}
	}
	if _, err := protoregistry.GlobalFiles.FindFileByPath("buf/validate/validate.proto"); err != nil {
		t.Errorf("the rules of buf.validate are not registered: %v", err)
	}
}
