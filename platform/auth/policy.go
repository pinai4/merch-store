package auth

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	reflectionpb "google.golang.org/grpc/reflection/grpc_reflection_v1"
	reflectionv1alphapb "google.golang.org/grpc/reflection/grpc_reflection_v1alpha"
)

// Rule is the access rule of one method: [Public], [Role] or [OptionalRole].
// The zero Rule is not a valid rule.
type Rule struct {
	public bool
	role   string
	// optional lets a call without a token pass; role applies to the others.
	optional bool
}

// Public returns the rule of a method that anyone may call without a token.
func Public() Rule {
	return Rule{public: true}
}

// Role returns the rule of a method that needs a valid token with the realm
// role name. Role panics when name is empty, because that is a mistake in
// the service's policy.
func Role(name string) Rule {
	if name == "" {
		panic("auth: Role needs a role name")
	}
	return Rule{role: name}
}

// OptionalRole returns the rule of a method that serves guests and users: a
// call without an authorization header is one of a guest, and a call with the
// header needs a valid token with the realm role name, as with [Role]. A
// rejected token never turns the call into one of a guest. OptionalRole
// panics when name is empty, because that is a mistake in the service's
// policy.
func OptionalRole(name string) Rule {
	if name == "" {
		panic("auth: OptionalRole needs a role name")
	}
	return Rule{role: name, optional: true}
}

func (r Rule) valid() bool {
	return r.public || r.role != ""
}

// Policy maps the full name of every method a service serves, such as
// "/merch.catalog.v1.CatalogService/ListProducts", to its rule. A method
// without a rule is denied.
//
// The methods of the health service and of server reflection are public
// unless the policy has a rule for them.
type Policy map[string]Rule

// Check reports every method of services that has no valid rule, and every
// streaming method whose rule is not [Public], one per line. Pass the
// registered services of the server, srv.GetServiceInfo(), and stop at
// startup when Check fails.
//
// [UnaryInterceptor] checks unary calls only, so [Role] or
// [OptionalRole] on a streaming method would not be enforced.
func (p Policy) Check(services map[string]grpc.ServiceInfo) error {
	var errs []error
	for _, name := range slices.Sorted(maps.Keys(services)) {
		for _, m := range services[name].Methods {
			method := "/" + name + "/" + m.Name
			r, ok := p.rule(method)
			switch {
			case !ok:
				errs = append(errs, fmt.Errorf("%s: no rule in the auth policy", method))
			case (m.IsClientStream || m.IsServerStream) && !r.public:
				errs = append(errs, fmt.Errorf("%s: streaming method must be public, roles are checked for unary calls only", method))
			}
		}
	}
	return errors.Join(errs...)
}

// rule returns the rule of the full method name and whether it has one.
func (p Policy) rule(fullMethod string) (Rule, bool) {
	if r, ok := p[fullMethod]; ok {
		return r, r.valid()
	}
	if isPublicByDefault(serviceName(fullMethod)) {
		return Public(), true
	}
	return Rule{}, false
}

func isPublicByDefault(service string) bool {
	switch service {
	case healthpb.Health_ServiceDesc.ServiceName,
		reflectionpb.ServerReflection_ServiceDesc.ServiceName,
		reflectionv1alphapb.ServerReflection_ServiceDesc.ServiceName:
		return true
	}
	return false
}

// serviceName returns the service of a full method name "/service/method".
func serviceName(fullMethod string) string {
	service, _, _ := strings.Cut(strings.TrimPrefix(fullMethod, "/"), "/")
	return service
}
