package domain

// Dependency is a directed edge where DependentMAC depends on DependencyMAC.
type Dependency struct {
	DependentMAC  string
	DependencyMAC string
}
