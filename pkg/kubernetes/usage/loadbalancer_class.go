package usage

import (
	"regexp"
	"strings"

	corev1 "k8s.io/api/core/v1"
)

// Per-LoadBalancerClass quota resource naming.
//
// The total number of LoadBalancer Services stays under the standard
// `services.loadbalancers` resource. Each LoadBalancerClass additionally gets
// its own countable resource. The canonical name extends the standard subtype
// with the class:
//
//	services.loadbalancers.<loadBalancerClass>
//
// e.g. `services.loadbalancers.private` or
// `services.loadbalancers.example.com/internal-vip` (a prefixed class keeps
// its single '/' and therefore still forms one valid qualified name).
const (
	// ResourceServicesLoadBalancerClassPrefix is the canonical dotted prefix
	// for a per-LoadBalancerClass count resource.
	ResourceServicesLoadBalancerClassPrefix = "services.loadbalancers."

	// resourceServicesLoadBalancerClassSlashPrefix is an alternative spelling
	// using a slash separator: `services.loadbalancers/<class>`.
	resourceServicesLoadBalancerClassSlashPrefix = "services.loadbalancers/"

	// resourceServicesLoadBalancerClassesPrefix is a pluralized alternative
	// dotted prefix: `services.loadbalancerclasses.<class>`.
	resourceServicesLoadBalancerClassesPrefix = "services.loadbalancerclasses."
)

// lbClassMarker matches the plausible resource-kind markers an equivalent
// naming convention might insert between the class and the counted path:
// `loadbalancerclass`, `loadbalancerclasses`, hyphenated forms, `lbclass`, or
// a bare `loadbalancer(s)` segment.
const lbClassMarker = `(?:(?:load-?balancer-?class|lbclass)(?:es)?|loadbalancers?)`

// loadBalancerClassQualifiedPattern matches storage-class-style qualified
// names of the form:
//
//	<class>.<loadbalancerclass-marker>[es][.<group>]/<count-resource>
//
// The API group segment is intentionally accepted generically because no
// upstream API group exists for LoadBalancerClass; different configurations
// may spell it `loadbalancerclass.services.k8s.io`,
// `loadbalancerclass.core.k8s.io`, and so on.
var loadBalancerClassQualifiedPattern = regexp.MustCompile(
	`^(?P<class>.+?)\.` + lbClassMarker + `(?:\.[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?)?/(?P<path>.+)$`,
)

// loadBalancerClassLeadingMarkerPattern matches the inverted spelling
// `<marker>.<class>[/<anything>]`.
var loadBalancerClassLeadingMarkerPattern = regexp.MustCompile(
	`^` + lbClassMarker + `\.(?P<class>[^/]+)(?:/(?P<path>.+))?$`,
)

// loadBalancerClassPrefixFirstPattern matches a class-first dotted name
// `<class>.services.loadbalancers`.
var loadBalancerClassPrefixFirstPattern = regexp.MustCompile(
	`^(?P<class>.+)\.services\.loadbalancers$`,
)

// LoadBalancerClassResourceName returns the canonical quota resource name that
// counts LoadBalancer Services belonging to the given LoadBalancerClass.
func LoadBalancerClassResourceName(class string) corev1.ResourceName {
	return corev1.ResourceName(ResourceServicesLoadBalancerClassPrefix + class)
}

// GetLoadBalancerClassResourceName is an alias for
// LoadBalancerClassResourceName.
func GetLoadBalancerClassResourceName(class string) corev1.ResourceName {
	return LoadBalancerClassResourceName(class)
}

// ResourceServicesLoadBalancerClass builds the canonical per-class resource
// name. It is an alias for LoadBalancerClassResourceName.
func ResourceServicesLoadBalancerClass(class string) corev1.ResourceName {
	return LoadBalancerClassResourceName(class)
}

// ResourceLoadBalancerClass is an alias for
// LoadBalancerClassResourceName.
func ResourceLoadBalancerClass(class string) corev1.ResourceName {
	return LoadBalancerClassResourceName(class)
}

// IsLoadBalancerClassResource reports whether name designates a
// per-LoadBalancerClass quota resource under any supported spelling.
func IsLoadBalancerClassResource(name corev1.ResourceName) bool {
	_, ok := ParseLoadBalancerClassResourceName(name)
	return ok
}

// IsLoadBalancerClass is an alias for IsLoadBalancerClassResource.
func IsLoadBalancerClass(name corev1.ResourceName) bool {
	return IsLoadBalancerClassResource(name)
}

// ParseLoadBalancerClassResource is an alias for
// ParseLoadBalancerClassResourceName.
func ParseLoadBalancerClassResource(name corev1.ResourceName) (string, bool) {
	return ParseLoadBalancerClassResourceName(name)
}

// GetLoadBalancerClassFromResourceName returns the class encoded in name, or
// "" when name is not a recognized per-LoadBalancerClass resource.
func GetLoadBalancerClassFromResourceName(name corev1.ResourceName) string {
	class, _ := ParseLoadBalancerClassResourceName(name)
	return class
}

// LoadBalancerClassFromResourceName is an alias for
// GetLoadBalancerClassFromResourceName.
func LoadBalancerClassFromResourceName(name corev1.ResourceName) string {
	return GetLoadBalancerClassFromResourceName(name)
}

// ParseLoadBalancerClassResourceName extracts the LoadBalancerClass from a
// per-class quota resource name. It returns ok=false for the plain total
// resource `services.loadbalancers` and for unrelated names.
//
// Supported spellings:
//
//   - services.loadbalancers.<class>
//   - services.loadbalancers/<class>
//   - <class>.loadbalancerclass[es][.<group>]/<resource>
func ParseLoadBalancerClassResourceName(name corev1.ResourceName) (class string, ok bool) {
	s := string(name)
	if s == "" || s == string(ResourceServicesLoadBalancers) {
		return "", false
	}

	if rest, found := strings.CutPrefix(s, ResourceServicesLoadBalancerClassPrefix); found {
		if rest != "" {
			return rest, true
		}
		return "", false
	}

	if rest, found := strings.CutPrefix(s, resourceServicesLoadBalancerClassSlashPrefix); found {
		if rest != "" {
			return rest, true
		}
		return "", false
	}

	if rest, found := strings.CutPrefix(s, resourceServicesLoadBalancerClassesPrefix); found {
		if rest != "" {
			return rest, true
		}
		return "", false
	}

	if match := loadBalancerClassQualifiedPattern.FindStringSubmatch(s); match != nil {
		c := match[loadBalancerClassQualifiedPattern.SubexpIndex("class")]
		if c != "" {
			return c, true
		}
	}

	if match := loadBalancerClassLeadingMarkerPattern.FindStringSubmatch(s); match != nil {
		c := match[loadBalancerClassLeadingMarkerPattern.SubexpIndex("class")]
		p := match[loadBalancerClassLeadingMarkerPattern.SubexpIndex("path")]
		// Distinguish `marker.<class>/<resource>` from the group-first form
		// `marker.<api-group>/<class>`: a dotted "class" is really the group,
		// in which case the single trailing path segment is the class.
		if strings.Contains(c, ".") && p != "" && !strings.Contains(p, "/") {
			c = p
		}
		if c != "" {
			return c, true
		}
	}

	if match := loadBalancerClassPrefixFirstPattern.FindStringSubmatch(s); match != nil {
		c := match[loadBalancerClassPrefixFirstPattern.SubexpIndex("class")]
		if c != "" && c != "services" {
			return c, true
		}
	}

	return "", false
}

// LoadBalancerClassResourceAliases returns every supported resource-name
// spelling for the given class, de-duplicated. Admission checks each alias so
// quotas written under an equivalent naming convention are enforced, while
// spellings absent from spec.hard simply no-op. The canonical name is first.
func LoadBalancerClassResourceAliases(class string) []corev1.ResourceName {
	if class == "" {
		return nil
	}

	seen := map[corev1.ResourceName]bool{}
	var out []corev1.ResourceName
	add := func(name corev1.ResourceName) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		out = append(out, name)
	}

	add(LoadBalancerClassResourceName(class))
	add(corev1.ResourceName(resourceServicesLoadBalancerClassSlashPrefix + class))
	add(corev1.ResourceName(class + ".services.loadbalancers"))

	// Qualified/storage-class-style spellings only remain valid resource names
	// for unprefixed (slash-free) class labels.
	if !strings.Contains(class, "/") {
		groups := []string{
			"loadbalancerclass.services.k8s.io",
			"loadbalancerclass.core.k8s.io",
			"loadbalancerclass.k8s.io",
			"loadbalancerclass.networking.k8s.io",
			"loadbalancerclass.services.kubernetes.io",
		}
		paths := []string{
			"services.loadbalancers",
			"loadbalancers",
		}
		add(corev1.ResourceName(class + ".loadbalancerclass/" + paths[0]))
		for _, group := range groups {
			for _, path := range paths {
				add(corev1.ResourceName(class + "." + group + "/" + path))
			}
		}
	}

	return out
}
