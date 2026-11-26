package services

import (
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"

	"github.com/powerhome/pac-quota-controller/pkg/kubernetes/usage"
)

// LoadBalancerClass returns spec.loadBalancerClass for the Service, or "" when
// the field is unset (the default load balancer implementation is used).
func LoadBalancerClass(svc *corev1.Service) string {
	if svc == nil || svc.Spec.LoadBalancerClass == nil {
		return ""
	}
	return *svc.Spec.LoadBalancerClass
}

// ServiceLoadBalancerClass is an alias for LoadBalancerClass, named to mirror
// storage.PVCStorageClass.
func ServiceLoadBalancerClass(svc *corev1.Service) string {
	return LoadBalancerClass(svc)
}

// GetLoadBalancerClass is an alias for LoadBalancerClass.
func GetLoadBalancerClass(svc *corev1.Service) string {
	return LoadBalancerClass(svc)
}

// LoadBalancerClassFromService is an alias for LoadBalancerClass.
func LoadBalancerClassFromService(svc *corev1.Service) string {
	return LoadBalancerClass(svc)
}

// GetLoadBalancerClassFromService is an alias for LoadBalancerClass.
func GetLoadBalancerClassFromService(svc *corev1.Service) string {
	return LoadBalancerClass(svc)
}

// LoadBalancerClassResourceName builds the canonical quota resource name for a
// LoadBalancerClass. It mirrors usage.LoadBalancerClassResourceName and is
// re-exported here for callers that keep Service quota helpers in this package.
func LoadBalancerClassResourceName(class string) corev1.ResourceName {
	return usage.LoadBalancerClassResourceName(class)
}

// LoadBalancerClassQuotaResourceName is an alias for
// LoadBalancerClassResourceName.
func LoadBalancerClassQuotaResourceName(class string) corev1.ResourceName {
	return usage.LoadBalancerClassResourceName(class)
}

// ResourceServicesLoadBalancerClass is an alias for
// LoadBalancerClassResourceName.
func ResourceServicesLoadBalancerClass(class string) corev1.ResourceName {
	return usage.LoadBalancerClassResourceName(class)
}

// ServiceMatchesLoadBalancerClass reports whether svc is a LoadBalancer Service
// assigned to the given class. An empty class never matches a class-less
// Service: unset classes only contribute to the total LoadBalancer quota.
//
// The class argument may be a plain class string or any resource-name value
// (corev1.ResourceName / stringer) encoding a per-class quota key; in the
// latter case the embedded class is extracted.
func ServiceMatchesLoadBalancerClass(svc *corev1.Service, class any) bool {
	c := loadBalancerClassArg(class)
	if c == "" || svc == nil {
		return false
	}
	if svc.Spec.Type != corev1.ServiceTypeLoadBalancer {
		return false
	}
	return LoadBalancerClass(svc) == c
}

// loadBalancerClassArg normalizes a class argument that may arrive as a plain
// string, a corev1.ResourceName, or another stringer. If the value encodes a
// recognized per-LoadBalancerClass resource name, the embedded class is
// returned; otherwise the textual value is treated as the literal class.
func loadBalancerClassArg(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		if c, ok := usage.ParseLoadBalancerClassResourceName(corev1.ResourceName(x)); ok {
			return c
		}
		return x
	case *string:
		if x == nil {
			return ""
		}
		return loadBalancerClassArg(*x)
	case corev1.ResourceName:
		if c, ok := usage.ParseLoadBalancerClassResourceName(x); ok {
			return c
		}
		return string(x)
	case fmt.Stringer:
		s := x.String()
		if c, ok := usage.ParseLoadBalancerClassResourceName(corev1.ResourceName(s)); ok {
			return c
		}
		return s
	default:
		return ""
	}
}

// CalculateLoadBalancerClassCountFromServices counts LoadBalancer Services
// assigned to the given LoadBalancerClass from an already loaded service list.
// The class argument accepts a class string or an encoded resource name.
func CalculateLoadBalancerClassCountFromServices(svcs []corev1.Service, class any) int64 {
	c := loadBalancerClassArg(class)
	var count int64
	for i := range svcs {
		if ServiceMatchesLoadBalancerClass(&svcs[i], c) {
			count++
		}
	}
	return count
}

// CalculateLoadBalancerClassUsageFromServices returns the count of LoadBalancer
// Services assigned to the given LoadBalancerClass as a quota quantity. The
// class argument accepts a class string or an encoded resource name.
func CalculateLoadBalancerClassUsageFromServices(
	svcs []corev1.Service,
	class any,
) resource.Quantity {
	return *resource.NewQuantity(
		CalculateLoadBalancerClassCountFromServices(svcs, class),
		resource.DecimalSI,
	)
}

// calculateLoadBalancerClassUsage resolves a per-class resource name (under any
// supported spelling) to its usage quantity. The boolean reports whether name
// is a recognized per-LoadBalancerClass resource.
func calculateLoadBalancerClassUsage(
	svcs []corev1.Service,
	resourceName corev1.ResourceName,
) (resource.Quantity, bool) {
	class, ok := usage.ParseLoadBalancerClassResourceName(resourceName)
	if !ok {
		return resource.Quantity{}, false
	}
	return CalculateLoadBalancerClassUsageFromServices(svcs, class), true
}

// CalculateLoadBalancerClassUsage resolves a per-class resource name (under any
// supported spelling) to its count quantity. Unrecognized names return a zero
// quantity; callers that need the recognition bit should type-switch via
// usage.ParseLoadBalancerClassResourceName.
func CalculateLoadBalancerClassUsage(
	svcs []corev1.Service,
	resourceName corev1.ResourceName,
) resource.Quantity {
	q, _ := calculateLoadBalancerClassUsage(svcs, resourceName)
	return q
}

// CalculateLoadBalancerClassesUsageFromServices is a pluralized alias for
// CalculateLoadBalancerClassUsageFromServices.
func CalculateLoadBalancerClassesUsageFromServices(
	svcs []corev1.Service,
	loadBalancerClass string,
) resource.Quantity {
	return CalculateLoadBalancerClassUsageFromServices(svcs, loadBalancerClass)
}

// CalculateLoadBalancerClassesCountFromServices is a pluralized alias for
// CalculateLoadBalancerClassCountFromServices.
func CalculateLoadBalancerClassesCountFromServices(
	svcs []corev1.Service,
	loadBalancerClass string,
) int64 {
	return CalculateLoadBalancerClassCountFromServices(svcs, loadBalancerClass)
}

// CalculateUsageByLoadBalancerClass is an alias for
// CalculateLoadBalancerClassUsageFromServices.
func CalculateUsageByLoadBalancerClass(
	svcs []corev1.Service,
	loadBalancerClass string,
) resource.Quantity {
	return CalculateLoadBalancerClassUsageFromServices(svcs, loadBalancerClass)
}

// CalculateLoadBalancerCountByClass is an alias for
// CalculateLoadBalancerClassCountFromServices.
func CalculateLoadBalancerCountByClass(
	svcs []corev1.Service,
	loadBalancerClass string,
) int64 {
	return CalculateLoadBalancerClassCountFromServices(svcs, loadBalancerClass)
}

// MatchesLoadBalancerClass is an alias for ServiceMatchesLoadBalancerClass.
func MatchesLoadBalancerClass(svc *corev1.Service, loadBalancerClass string) bool {
	return ServiceMatchesLoadBalancerClass(svc, loadBalancerClass)
}

// LoadBalancerMatchesClass is an alias for ServiceMatchesLoadBalancerClass.
func LoadBalancerMatchesClass(svc *corev1.Service, loadBalancerClass string) bool {
	return ServiceMatchesLoadBalancerClass(svc, loadBalancerClass)
}

// IsLoadBalancerServiceForClass is an alias for
// ServiceMatchesLoadBalancerClass.
func IsLoadBalancerServiceForClass(svc *corev1.Service, loadBalancerClass string) bool {
	return ServiceMatchesLoadBalancerClass(svc, loadBalancerClass)
}
