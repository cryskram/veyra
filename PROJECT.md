# Veyra

> Procedural wallpapers generated from the structure of software, systems, and technical data.

Veyra is a developer-centric procedural visualization engine that transforms technical data into high-resolution visual compositions.

A project, repository, dependency graph, Kubernetes cluster, AST, filesystem, API topology, or other structured data becomes a visual artifact that can be used as a desktop wallpaper.

The goal is not to make generic wallpapers.

The goal is to make **visual fingerprints of technical systems**.

---

# 1. Vision

Given a technical data source:

```text
Technical Data
      
   Extract
      
 Semantic Data
      
   Compose
      
   Scene Graph
      
   Render
      
 Wallpaper
```

Example:

```bash
veyra D:\TAP\horizon
```

Veyra should inspect the project, detect available sources, and allow the user to choose what to visualize.

For example:

```text
Detected sources:

   Git repository
   Filesystem
   Go project
   Dependencies
   Kubernetes
   OpenAPI

What would you like to visualize?

  > Auto
    Filesystem
    Dependencies
    Git history
    Git branches
    Code structure
    Generative
```

The eventual experience should feel like a native developer tool rather than a wallpaper customization application.

---

# 2. Core Principles

## 2.1 Data is not presentation

Extractors must understand data.

Layouts must understand structure.

Compositions must understand visual meaning.

Renderers must understand graphics.

Themes must understand visual appearance.

No layer should leak unnecessary knowledge into another layer.

---

## 2.2 Extensibility is a core requirement

Adding a new extractor should not require modifying a giant central switch statement.

Adding a new renderer should not require changing existing extractors.

Adding a new style should not require changing the semantic data model.

Adding a theme should ideally require only adding a theme definition.

The architecture should make extension boring.

Boring extension is good extension.

---

## 2.3 Deterministic generation

Veyra should support deterministic procedural generation.

Given:

```text
same data
+
same configuration
+
same seed
```

the output should be reproducible.

Example:

```bash
veyra . --seed 12345
```

This is important for:

- debugging
- testing
- screenshots
- reproducible wallpapers
- comparing renderer changes

---

## 2.4 Visual quality matters

The output should not look like a developer dashboard pasted onto a wallpaper.

The technical structure should be transformed into a coherent visual composition.

Prioritize:

- hierarchy
- composition
- spacing
- contrast
- depth
- controlled randomness
- subtle effects
- typography
- color harmony
- negative space

The system should be capable of producing sparse, elegant compositions as well as dense technical ones.

---

## 2.5 The CLI comes first

The initial product is:

```bash
veyra <source>
```

The interactive UI comes later.

The UI should consume the same core engine rather than becoming the primary implementation.

Eventually:

```text
                Veyra Core
                    
          
                            
         CLI      Studio     API
```

---

# 3. Data Sources

The long-term data source ecosystem includes:

1. Git commit graphs
2. GitHub contribution graphs
3. Network topologies
4. Filesystem trees
5. Kubernetes clusters
6. API call graphs
7. Programming language syntax / ASTs
8. Random geometric systems
9. Constellation-style node graphs
10. Circuit-board patterns
11. Terminal output
12. Package/dependency ecosystems
13. Docker/container topology
14. Infrastructure-as-code
15. Cloud architecture
16. OpenTelemetry traces
17. Database relationships
18. CI/CD pipelines
19. Process trees
20. Other naturally structured technical data

Not all of these belong in the MVP.

The extractor architecture must allow new data sources to be added without modifying the core pipeline.

---

# 4. MVP

The first version should deliberately be small.

## Data Sources

### Filesystem

Extract:

- directories
- files
- extensions
- depth
- file sizes
- file counts
- directory relationships

### Git

Extract:

- commits
- branches
- merges
- authors
- timestamps
- changed files
- commit frequency
- commit relationships

### Dependencies

Initially support common ecosystems where practical.

Start with:

- Go
- npm / package.json
- Python
- Cargo

Expand later.

---

## Layouts

Initial layouts:

### Force-directed

Useful for:

- dependencies
- Git relationships
- generic graphs
- network structures

### Hierarchical

Useful for:

- filesystem
- AST
- dependency trees

### Radial

Useful for:

- repository structures
- dependency ecosystems
- constellation compositions

---

## Initial Styles

### Constellation

Nodes and edges arranged as a star-field-like technical graph.

### Circuit

Orthogonal or semi-orthogonal paths, traces, junctions, and glowing components.

### Minimal

Sparse geometry, restrained color, large negative space.

The initial set is intentionally small. The architecture must support many more styles later without changing the core pipeline.

---

# 5. Themes

Themes are a first-class, extensible part of Veyra.

Tokyo Night is one theme family among many. It must not be treated as the default visual identity of the entire application.

Veyra should ship with a small collection of built-in themes while allowing users to create, customize, import, and share their own themes.

Possible built-in themes may include:

- Tokyo Night
- Tokyo Night Storm
- Tokyo Night Moon
- Tokyo Night Day
- Catppuccin
- Gruvbox
- Nord
- Dracula
- Solarized
- Monokai
- One Dark
- Everforest
- Synthwave
- Paper
- Terminal Green
- High Contrast
- Black & White

These are examples, not requirements for the MVP.

The theme system must be completely data-driven.

A theme should define semantic visual roles rather than renderer-specific colors.

Example:

```yaml
name: tokyo-night

palette:
  background: "#1a1b26"
  foreground: "#c0caf5"

  primary: "#7aa2f7"
  secondary: "#bb9af7"
  accent: "#7dcfff"

  success: "#9ece6a"
  warning: "#e0af68"
  error: "#f7768e"

  muted: "#565f89"

visual:
  background:
    type: solid

  glow:
    intensity: 0.8
    radius: 24

  edges:
    opacity: 0.45

  nodes:
    saturation: 0.9

  particles:
    opacity: 0.5
```

The exact schema should evolve during implementation.

Themes may eventually control:

- background colors
- foreground colors
- primary and secondary colors
- semantic accents
- node colors
- edge colors
- gradients
- glow colors
- particle colors
- grid colors
- text colors
- opacity
- saturation
- contrast
- effect intensity
- typography where appropriate

A renderer must ask the theme for semantic roles.

It must not contain hard-coded theme names.

Bad:

```go
if theme == "tokyo-night" {
    color = "#7aa2f7"
}
```

Good:

```go
color := theme.Color(theme.Primary)
```

The same style should work with completely different themes.

For example:

```text
Dependency Graph
      
       Tokyo Night
       Nord
       Dracula
       Gruvbox
       Synthwave
       Custom User Theme
```

The theme should change the visual language without changing the underlying data or composition.

---

## 5.1 User Themes

Users should eventually be able to place custom themes in a user-level theme directory.

For example:

```text
~/.config/veyra/themes/
 my-midnight.yaml
 amber-terminal.yaml
 cyberpunk.yaml
 university.yaml
```

Then:

```bash
veyra . --theme my-midnight
```

should work without modifying Veyra itself.

---

## 5.2 Project-local Themes

Projects should optionally be able to carry their own themes.

Example:

```text
project/
 .veyra/
    themes/
        project-theme.yaml
```

This allows repositories, teams, or organizations to distribute visual identities with their projects.

---

## 5.3 Theme Discovery

The theme registry should eventually discover:

1. Built-in themes
2. Project-local themes
3. User themes
4. Future plugin-provided themes

This allows the ecosystem to grow independently from Veyra releases.

Eventually users should be able to share themes as standalone files or theme packages.

---

# 6. Architecture

The conceptual architecture is:

```text
                       
                            CLI       
                       
                               
                               
                     
                         Discovery     
                     
                              
                              
                     
                         Extractors    
                     
                              
                              
                     
                       Semantic Data   
                            IR         
                     
                              
                              
                     
                       Data Mapping    
                     
                              
                              
                     
                      Layout /         
                      Composition      
                     
                              
                              
                     
                         Scene IR      
                     
                              
                              
                     
                         Renderer      
                     
                              
                              
                     
                      Wallpaper Export 
                     
```

Themes and styles are inputs to composition/rendering, not a late post-processing stage:

```text
                         Semantic Data
                              
                              
                       Data Mapping
                              
                              
                    Layout / Composition
                               
                               
                    Theme      Style
                               
                       
                            
                         Scene IR
                            
                            
                         Renderer
                            
                            
                           PNG
```

The key separation is:

```text
Style = how the data is visualized
Theme = what visual language it uses
```

---

# 7. Semantic Data IR

The semantic data model is the most important architectural component.

It must not contain pixel coordinates or rendering-specific concepts.

It represents what the data means.

Conceptually:

```go
type Data struct {
    Metadata   Metadata
    Entities   []Entity
    Relations  []Relation
    Groups     []Group
    Sequences  []Sequence
    Metrics    []Metric
}
```

---

## Entity

An entity represents a meaningful object.

Examples:

```text
file
directory
commit
branch
package
function
service
pod
API endpoint
author
process
```

Conceptually:

```go
type Entity struct {
    ID         EntityID
    Kind       string
    Label      string
    Attributes map[string]any
    Metrics    map[string]float64
}
```

The model should remain flexible.

Avoid creating hundreds of rigid types too early.

---

## Relation

Represents a meaningful relationship.

Examples:

```text
imports
depends_on
contains
calls
merges_into
connects_to
created_by
belongs_to
```

Conceptually:

```go
type Relation struct {
    ID         RelationID
    Source     EntityID
    Target     EntityID
    Kind       string
    Weight     float64
    Attributes map[string]any
}
```

---

## Groups

Groups represent semantic clusters.

Examples:

```text
src/
tests/
backend/
frontend/
package family
Kubernetes namespace
Git branch
team
```

---

## Metrics

Metrics provide numerical information that can later be mapped into visual properties.

Examples:

```text
commit_count
file_size
line_count
dependency_count
centrality
depth
recency
churn
frequency
complexity
```

Metrics must remain independent from how they are visualized.

---

# 8. Data Mapping

A separate mapping stage converts semantic properties into visual variables.

Example:

```text
commit_count
      
normalize
      
logarithmic curve
      
node radius
```

Another:

```text
dependency_count
      
normalize
      
edge thickness
```

Another:

```text
file churn
      
color intensity
```

Potential visual targets:

```text
position
radius
size
opacity
brightness
color
stroke width
particle count
glow intensity
density
rotation
depth
```

This subsystem should prevent renderers from becoming full of domain-specific logic.

---

# 9. Scene IR

After composition, the data becomes a visual scene.

The scene contains graphical intent but should remain renderer-independent.

Conceptually:

```go
type Scene struct {
    Width      float64
    Height     float64
    Background Color
    Layers     []Layer
}
```

Layers may contain:

```text
paths
circles
polygons
text
particles
groups
gradients
effects
```

Example:

```text
Scene
 Background
 Star Field
 Graph Edges
 Graph Nodes
 Labels
 Glow
 Vignette
```

The renderer consumes the scene.

---

# 10. Extractor Interface

Extractors are responsible for turning a source into semantic data.

Conceptually:

```go
type Extractor interface {
    ID() string
    Name() string

    Detect(
        ctx context.Context,
        source Source,
    ) Detection

    Extract(
        ctx context.Context,
        source Source,
    ) (*model.Data, error)
}
```

The extractor must not know:

- screen resolution
- wallpaper dimensions
- colors
- visual styles
- rendering backend

---

# 11. Discovery

Each extractor should be able to determine whether it can operate on a source.

For example:

```text
FilesystemExtractor
    always available for directories

GitExtractor
    available if .git exists

GoExtractor
    available if go.mod exists

NPMExtractor
    available if package.json exists

KubernetesExtractor
    available if Kubernetes manifests are detected
```

The CLI can therefore automatically discover available visualizations.

No central source switch should be required.

---

# 12. Layout Interface

Layouts convert semantic structure into spatial arrangement.

Conceptually:

```go
type Layout interface {
    ID() string
    Name() string

    Layout(
        ctx context.Context,
        data *model.Data,
        options LayoutOptions,
    ) (*LayoutResult, error)
}
```

Initial implementations:

```text
force
radial
hierarchical
```

Future:

```text
grid
timeline
orbital
organic
flow
tree
cluster
spiral
custom
```

---

# 13. Style / Composition Interface

Styles determine how structure becomes a visual composition.

A style should combine:

- layout information
- semantic mappings
- geometry
- effects
- visual hierarchy
- theme information

Conceptually:

```go
type Style interface {
    ID() string
    Name() string

    Compose(
        ctx context.Context,
        data *model.Data,
        layout *LayoutResult,
        theme Theme,
        options ComposeOptions,
    ) (*scene.Scene, error)
}
```

Initial styles:

```text
constellation
circuit
minimal
```

Future:

```text
galaxy
neural
blueprint
matrix
flowing
geometric
generative
terminal
```

---

# 14. Renderer Interface

Renderers turn the Scene IR into an actual image.

Conceptually:

```go
type Renderer interface {
    ID() string
    Name() string

    Render(
        ctx context.Context,
        scene *scene.Scene,
        options RenderOptions,
    ) (*RenderResult, error)
}
```

Potential backends:

```text
SVG
CPU raster
GPU
WebGPU
```

The first implementation should favor a simple, deterministic raster/vector path.

Do not build a complicated GPU renderer before the scene model is stable.

---

# 15. Theme Interface

Themes should expose semantic roles rather than forcing styles or renderers to know specific color values.

Conceptually:

```go
type Theme interface {
    ID() string
    Name() string

    Color(role ColorRole) Color
    Style() ThemeStyle
}
```

Potential semantic roles:

```text
background
foreground
primary
secondary
accent
muted
success
warning
error
node
edge
grid
glow
particle
```

The exact interface should be refined during implementation.

A theme should be usable across multiple styles.

---

# 16. Configuration

Veyra should support a project-level configuration file.

Example:

```yaml
source: auto

visual:
  style: constellation
  layout: radial

theme: tokyo-night

canvas:
  width: 3840
  height: 2160

seed: 12345

effects:
  glow: 0.8
  particles: 0.35
  noise: 0.15
  vignette: 0.4
```

Possible filename:

```text
.veyra.yaml
```

CLI flags should override configuration-file values.

---

# 17. Plugin Architecture

The internal architecture must use registries.

Conceptually:

```text
Extractor Registry
 filesystem
 git
 dependencies
 ast
 kubernetes

Layout Registry
 force
 radial
 hierarchical

Style Registry
 constellation
 circuit
 minimal

Renderer Registry
 svg

Theme Registry
 tokyo-night
 tokyo-night-storm
 tokyo-night-moon
 user-defined themes
```

Adding a plugin should involve registering it.

Avoid:

```go
switch sourceType {
case Git:
case Filesystem:
case Kubernetes:
case ...
}
```

as the primary extension mechanism.

---

# 18. External Plugins

External plugin support is a later goal.

Do not implement dynamic shared-library plugins during the MVP.

Investigate WebAssembly/WASI plugins after the internal extension architecture is stable.

Potential future model:

```text
Veyra
  
   Plugin Runtime
         GitHub plugin
         Docker plugin
         Terraform plugin
         Prometheus plugin
         Custom extractor
         Custom style
         Custom theme
```

The external plugin API should be designed only after the internal interfaces have proven themselves.

---

# 19. Go Technology Direction

Veyra will be implemented in Go.

Primary reasons:

- excellent CLI ecosystem
- fast startup
- simple distribution
- excellent concurrency
- strong filesystem tooling
- strong networking ecosystem
- excellent Kubernetes ecosystem
- straightforward deployment
- developer-friendly language
- easy cross-compilation

The project should remain idiomatic Go.

Do not recreate Rust in Go.

Do not over-engineer abstractions.

Prefer small interfaces and explicit data flow.

---

# 20. Initial Go Repository Structure

Proposed starting structure:

```text
veyra/

 cmd/
    veyra/
        main.go

 internal/
   
    model/
       data.go
       entity.go
       relation.go
       group.go
       metric.go
   
    scene/
       scene.go
       layer.go
       geometry.go
       path.go
       shape.go
       effects.go
   
    extractor/
       extractor.go
       detection.go
       registry.go
       filesystem/
       git/
       dependencies/
   
    layout/
       layout.go
       registry.go
       force/
       radial/
       hierarchical/
   
    compose/
       style.go
       registry.go
       mapping.go
       constellation/
       circuit/
       minimal/
   
    render/
       renderer.go
       registry.go
       svg/
   
    theme/
       theme.go
       loader.go
       registry.go
       builtin/
   
    discovery/
       discovery.go
   
    config/
       config.go
       loader.go
   
    app/
        app.go

 themes/
    tokyo-night.yaml
    tokyo-night-storm.yaml
    tokyo-night-moon.yaml

 examples/

 testdata/

 docs/
    architecture.md
    data-model.md
    scene-model.md
    renderer-api.md
    extractor-api.md
    plugin-api.md
    themes.md
    adr/

 go.mod
 go.sum
 README.md
 LICENSE
 PROJECT.md
```

This is a starting point, not a sacred directory tree.

If implementation reveals that a package boundary is wrong, change it.

---

# 21. CLI Design

Initial command:

```bash
veyra <path>
```

Examples:

```bash
veyra .
veyra ./horizon
veyra D:\TAP\horizon
```

Useful future commands:

```bash
veyra scan .
veyra generate .
veyra preview .
veyra themes
veyra styles
veyra layouts
veyra plugins
```

Initial flags:

```text
--source
--style
--layout
--theme
--size
--seed
--output
```

Examples:

```bash
veyra . --source git

veyra . --style constellation

veyra . --theme tokyo-night

veyra . --size 3840x2160

veyra . --seed 12345
```

---

# 22. Automatic Mode

The default experience should eventually be:

```bash
veyra .
```

Veyra detects available sources.

Example:

```text
Scanning project...

Git repository             
Go module                  
Filesystem                 
Dependency graph           
Kubernetes manifests       

Available visualizations:

  1. Auto
  2. Filesystem
  3. Dependencies
  4. Git history
  5. Git branches
  6. Code structure
  7. Generative
```

`Auto` should select a useful visualization based on detected data.

---

# 23. Performance Requirements

Performance matters, but correctness and visual quality come first.

Important goals:

- avoid unnecessary allocations
- process large graphs efficiently
- parallelize independent work
- keep memory usage predictable
- support large resolutions
- support deterministic rendering
- avoid blocking the UI in future interactive modes

Potentially parallelizable stages:

```text
extraction
metric calculation
layout calculations
particle generation
layer generation
render preparation
```

Do not prematurely optimize.

Profile first.

---

# 24. Rendering Strategy

The first renderer should prioritize simplicity and portability.

Preferred conceptual pipeline:

```text
Scene
 
Vector representation
 
Rasterization
 
PNG
```

SVG is a useful first intermediate representation because it provides:

- scalable geometry
- paths
- gradients
- filters
- text
- easy debugging
- easy inspection
- deterministic output

A future GPU backend can consume the same Scene IR.

---

# 25. Effects

Initial effects:

```text
Glow
Gradient
Opacity
Vignette
Noise
Particle field
Blur
```

Later:

```text
Bloom
Depth
Chromatic aberration
Motion trails
Distortion
Displacement
Scanlines
CRT effects
Film grain
Atmospheric fog
```

Effects should operate at the scene/rendering level rather than being hard-coded into individual data extractors.

---

# 26. Visual Mapping Examples

### Git

```text
commit frequency  node size
commit age  opacity
branch  color
merge  node emphasis
author  color family
changed files  edge density
```

### Filesystem

```text
directory depth  position
file size  node radius
file count  cluster density
extension  color
directory  grouping
```

### Dependencies

```text
dependency count  node size
dependency direction  edge direction
package depth  radial distance
centrality  brightness
```

### AST

```text
syntax type  geometry
nesting depth  distance
function complexity  size
calls  edges
modules  clusters
```

---

# 27. Visual Style Philosophy

A style should not simply decorate data.

It should reinterpret data.

For example, the same dependency graph could become:

### Constellation

```text
nodes = stars
edges = faint connections
central nodes = brighter stars
```

### Circuit

```text
nodes = components
edges = traces
clusters = boards
dependencies = routing
```

### Galaxy

```text
nodes = celestial bodies
centrality = gravitational mass
edges = orbital relationships
```

### Blueprint

```text
nodes = technical components
edges = drafting lines
groups = architectural sections
```

The semantic data remains unchanged.

Only the visual interpretation changes.

---

# 28. Style and Theme Independence

Styles and themes must remain independently composable.

For example:

```text
Git Graph
  Constellation + Tokyo Night
  Constellation + Nord
  Constellation + Dracula
  Circuit + Tokyo Night
  Circuit + Gruvbox
  Galaxy + Synthwave
  Minimal + Custom
```

This means the number of possible visual combinations can grow without requiring a new implementation for every combination.

Do not create styles such as:

```text
tokyo-night-constellation
nord-constellation
dracula-constellation
tokyo-night-circuit
```

That approach does not scale.

Use:

```text
style = constellation
theme = tokyo-night
```

instead.

---

# 29. Deterministic Randomness

All procedural randomness should be driven through an explicit seed.

Avoid global random state.

Conceptually:

```go
type RandomSource struct {
    Seed int64
}
```

Different stages should derive deterministic sub-seeds where appropriate.

Example:

```text
seed
  layout
  particles
  stars
  noise
  effects
```

Changing particle randomness should not unexpectedly move every graph node.

---

# 30. Testing Strategy

Tests should exist at multiple levels.

## Unit tests

Test:

- extractors
- detection
- normalization
- mappings
- layouts
- theme parsing
- scene construction
- registries

## Snapshot tests

Useful for:

- scene IR
- generated SVG
- configuration parsing

## Golden images

Eventually maintain reference images for important renderers.

Example:

```text
testdata/
 filesystem/
 git/
 dependencies/
 rendering/
```

Visual changes should be intentional.

---

# 31. Development Phases

## Phase 0: Foundation

Implement:

- Go module
- CLI skeleton
- package structure
- core IDs
- semantic Data model
- Scene model
- registry system
- configuration system
- theme system
- at least two built-in themes

No fancy rendering yet.

---

## Phase 1: Filesystem

Implement:

```text
filesystem extractor
      
semantic graph
      
radial layout
      
basic scene
      
SVG renderer
      
PNG
```

Goal:

```bash
veyra .
```

produces a technically meaningful image.

It does not need to be beautiful yet.

---

## Phase 2: First beautiful renderer

Implement:

```text
Constellation
Theme system
Glow
Particles
Gradient
Vignette
```

At least two visually distinct themes should be used to validate that styles and themes remain independent.

Goal:

> The generated image should be something we would actually want as a wallpaper.

---

## Phase 3: Git

Implement:

- commit extraction
- branches
- merges
- timestamps
- authors
- changed files

Add Git-specific mappings.

---

## Phase 4: Dependencies

Implement dependency extraction for the first supported ecosystems.

Generate dependency constellations and circuits.

---

## Phase 5: Multiple styles

Add:

```text
Circuit
Minimal
Galaxy
Blueprint
```

---

## Phase 6: Theme Ecosystem

Implement:

- built-in theme discovery
- user theme discovery
- project-local themes
- theme validation
- theme listing
- custom theme loading

Example:

```bash
veyra themes
```

should eventually show:

```text
Built-in:

  Tokyo Night
  Tokyo Night Storm
  Tokyo Night Moon
  Nord
  Dracula

User:

  My Midnight
  Amber Terminal

Project:

  Horizon
```

---

## Phase 7: Automatic discovery

Make:

```bash
veyra .
```

feel intelligent.

---

## Phase 8: Interactive preview

Add a UI that allows:

```text
source
style
layout
theme
resolution
seed
effects
```

to be changed interactively.

---

## Phase 9: Performance

Profile large repositories.

Optimize:

- graph processing
- layout
- scene generation
- rasterization
- memory
- parallelism

---

## Phase 10: Advanced Sources

Add:

```text
AST
Kubernetes
API
network
GitHub
terminal
OpenTelemetry
cloud
```

incrementally.

---

## Phase 11: External Plugins

Investigate:

```text
WASM/WASI
```

for user-created extractors, styles, renderers, and themes.

---

# 32. Things We Should NOT Do Yet

Do not:

- build the UI first
- support every data source
- build a GPU renderer
- implement WASM plugins
- create a giant configuration system
- support dozens of image formats
- build a marketplace
- build cloud synchronization
- over-engineer interfaces
- optimize before profiling
- create 30 renderer styles before one is beautiful
- hard-code a single visual theme into the architecture

The first milestone is a **beautiful filesystem/Git visualization generated entirely through the core pipeline**.

---

# 33. Architectural Decision Records

Important architectural decisions should be documented.

Create:

```text
docs/adr/
```

Examples:

```text
ADR-001-go.md
ADR-002-semantic-data-ir.md
ADR-003-scene-ir.md
ADR-004-svg-rendering.md
ADR-005-plugin-registry.md
ADR-006-deterministic-generation.md
ADR-007-theme-system.md
```

Each ADR should explain:

```text
Context
Decision
Alternatives
Consequences
```

This prevents the project from slowly becoming a pile of decisions nobody remembers making.

---

# 34. Definition of Done for the First Milestone

The first meaningful milestone is complete when:

```text
[ ] Go project builds
[ ] CLI accepts a directory
[ ] Filesystem extractor works
[ ] Data IR exists
[ ] Radial layout works
[ ] Scene IR exists
[ ] Constellation style exists
[ ] Theme loading works
[ ] At least two built-in themes exist
[ ] User-defined theme loading works
[ ] Theme registry works
[ ] Renderer has no hard-coded theme colors
[ ] SVG renderer works
[ ] PNG export works
[ ] 1920x1080 works
[ ] 3840x2160 works
[ ] Seeded generation is deterministic
[ ] Basic tests exist
[ ] Example wallpaper exists
```

The resulting command should be:

```bash
veyra ./some-project
```

and produce a wallpaper.

---

# 35. The North Star

Veyra should eventually make this possible:

```bash
veyra ./my-project
```

and turn:

```text
10,000 files
50,000 commits
800 dependencies
120 contributors
```

into something that feels less like statistics and more like **a visual fingerprint of the system**.

The underlying data is technical.

The result is artistic.

That tension is the product.

---

# 36. Engineering Rule

When choosing between two implementations, prefer the one that preserves this separation:

```text
DATA
  
MEANING
  
STRUCTURE
  
COMPOSITION
  
GRAPHICS
```

If a Git-specific concept appears inside a renderer, stop and reconsider.

If a color appears inside an extractor, stop and reconsider.

If a pixel coordinate appears inside the semantic data model, stop and reconsider.

If a theme name appears inside a style implementation, stop and reconsider.

Keep the boundaries clean.

---

# 37. First Task for the Coding Agent

Do not immediately implement the entire project.

The first coding session should:

1. Initialize the Go module.
2. Create the initial package structure.
3. Implement the minimal semantic Data model.
4. Implement the minimal Scene model.
5. Define Extractor, Layout, Style, Renderer, and Theme interfaces.
6. Implement registries for each extension point.
7. Implement basic theme loading and validation.
8. Create the CLI skeleton.
9. Add a basic `veyra --help`.
10. Add unit tests for the core models and registries.
11. Do not implement Git, AST, Kubernetes, GPU rendering, or UI yet.

Before moving to the next phase, review the interfaces and package boundaries.

The architecture should be allowed to change if implementation reveals a better abstraction.

---

# 38. Working Philosophy

Veyra is a long-term project.

Optimize for:

```text
clarity
composability
visual quality
developer experience
performance
experimentation
```

The architecture should make it easy to answer:

> "What happens if I take this completely unrelated technical dataset and turn it into a wallpaper?"

If the answer is:

> "Write an extractor, map it into the semantic model, choose a composition, apply a theme, and render it."

then the architecture is doing its job.

---

**Project name:** Veyra

**CLI:** `veyra`

**Language:** Go

**Primary product:** Procedural technical visualization / wallpaper generator

**Primary architectural goal:** Build an extensible engine where data sources, layouts, styles, themes, renderers, and future plugins can evolve independently.

**Current priority:** Architecture  core IR  registries  theme system  filesystem MVP  beautiful renderer

