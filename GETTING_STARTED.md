# Canopy Flight

## Fly

On Linux x86-64, extract the binary archive and run `./canopy-flight` in a graphical session with a working Vulkan driver. Both starting elevation tiles and all models are built into the executable. Add `-offline` to prevent terrain downloads.

To build from this checkout, run the following in the canopy-flight directory.

```sh
go run .
```

Use Go 1.27.1. A standalone clone downloads the engine versions pinned in [go.mod](go.mod). No sibling checkouts are required.

When developing the engine, include Canopy Flight in the parent Go workspace alongside the matching engine modules. Run `go run ./canopy-flight -offline` from the workspace root. To compare a local change with the pinned build, run `GOWORK=off go run . -offline` from this directory.

| Control | Action |
| --- | --- |
| A / D or left / right | Bank and steer within the clearing |
| W / S or up / down | Take control of altitude, from 5 to 62 metres above terrain |
| Space or left Shift | Boost from 9 to 18 metres per second |
| C | Cycle through the chase camera and two side views |
| B | Toggle the high chase camera |
| H | Toggle a higher sun angle |
| G | Toggle enhanced sun shafts when fog and sun shadows are on |
| V | Toggle volumetric mist |
| J | Toggle distance haze |
| R | Centre the chase camera and resume automatic altitude |
| M | Toggle camera motion blur |
| F | Toggle depth of field |
| L | Toggle vignette, contrast and vibrance together |
| P | Pause or resume |
| K | Save the current flight |
| Esc | Quit |

The save slot lives under the user configuration directory at `canopy-flight/flight.json`. Use `-autosave` to update it on a normal exit. Use `-resume` to restore the route, forest seed, flock, elapsed animation, position, speed and camera. A resumed flight starts unpaused. The saved settings take precedence over route flags.

The camera focuses on the trogon and protects its wings from motion blur. The forest and coast use the same lens settings. Pass `-no-motion-blur`, `-no-dof` or `-no-grade` individually or together at startup. These settings apply to the running session, including resumed flights.

A single PNG has no previous camera pose. To capture motion blur, render a sequence and use a frame after the first.

```sh
go run . -offline -frames 72 -fps 24 -output flight-frames
```

## GPU flock stress test

[Watch 64,000 birds turn over the valley at sunset](media/murmuration.mp4) · [See the million-bird frame](media/million-birds.png)

Run from this directory to fly above the canopy with a million additional birds.

```sh
go run . -offline -birds 0 -murmuration 1000000
```

Start at 100,000 for a more open formation. The `-murmuration` flag accepts 0 through 1,000,000 and defaults to zero. The regular `-birds` companions and the lead trogon are separate. The flock size is saved with the flight. Use `-seed` to change the formation and `-time` to begin farther along the route.

Groups of up to 128 birds follow a shared path with a delay. A turn at the front travels through the flock as the back catches up. The formation folds over itself, opens into two streams and closes again. Each distant bird uses four triangles. Three GPU blend shapes animate the wing tips and the slower drift within each group. This is a procedural rendering test without individual AI or collision avoidance.

### Watch or record the flock

Use `-flock-camera` for a wide sunset view without the chase bird or its companions. Press **H** to switch to daylight or **B** to return to the overhead chase view. Leave out `-video` to watch live.

```sh
go run . -offline -flock-camera -murmuration 64000 \
  -width 1920 -height 1080 -fps 60 -frames 1200 -video sunset.mp4
```

The desktop exporter streams frames directly to FFmpeg. Install FFmpeg with libx264 on your path and choose an unused filename with an existing parent directory. MP4 capture requires even dimensions. Each output frame is rendered at a fixed timestep. The 20-second clip is silent.

### Measure frame time

```sh
GOD3_GFX_BACKEND=vulkan go test -run '^$' -bench '^BenchmarkMurmurationGPU$' -benchtime=60x -v .
```

This runs the same 1280×720 view with 0, 10,000, 100,000, 500,000 and 1,000,000 flock birds. The route stays fixed while the birds and atmosphere animate. Each timed frame includes scene preparation, rendering and synchronous readback. Startup, warmup and PNG encoding are excluded. The benchmark rejects software adapters and checks that all expected chunks are submitted for GPU morphing.

Use `CANOPY_CPU_CASTERS=1` to compare CPU shadow culling on the same GPU. Use `CANOPY_FAST=1` for the reduced resolution preset. The GPU caster count includes forest objects and counts candidates before rejection. Draw counts cover the whole frame.

## Browser demo

Build the same flight as WebAssembly with Go 1.27.1. Run these commands from the checkout on Linux or macOS.

```sh
./web/build.sh
python3 -m http.server 8080 --bind 127.0.0.1 --directory web
```

Open [localhost:8080](http://localhost:8080) in a WebGPU browser with hardware acceleration. The first load transfers about 39 MiB. The browser starts in Fast mode with bundled terrain. Select [TAA + FSR 1](http://localhost:8080/?quality=temporal) for temporal filtering and sharper edges. Changing presets restarts the flight. Press **C** to switch cameras. Use the desktop version for save files and PNG exports.

Tested in Chromium with hardware Vulkan. Headless software rendering produced a blank canvas. If WebGPU is unavailable, [watch the native flight](media/temporal.mp4).

## Upscaling and motion

Use `go run . -offline -upscale fsr1 -low-latency` to shade at 75% of each display dimension and reconstruct detail with AMD FSR 1. The low-latency option limits the GPU queue to one frame. Both settings are optional. For a comparison at the same resolution, run `-fast -upscale bilinear` and then `-fast -upscale fsr1`.

Temporal AA tracks individual bird parts as they move. To export a one-second sequence with a GPU-generated midpoint between each pair of rendered frames, choose a fresh output directory.

```sh
go run . -offline -aa taa -upscale fsr1 -width 960 -height 540 -output frames -frames 24 -fps 24 -interpolate
```

Play the 47 PNG files at 48 fps. Even-numbered images are rendered frames. Odd numbers are midpoints, or a held image if history is unavailable. This option only affects sequence export. It does not change the live presentation rate.

Guide a trogon through a mountain rainforest in Brazil. The flight starts in the Serra do Mar, among palms, flowers and hanging vines. Leave the controls alone and the bird climbs above the canopy, follows the ridges and glides back into the trees. The default flock includes 135 other birds.

[Forest flight](media/temporal.mp4) · [AA comparison](media/aa-comparison.mp4) · [Earlier coastal profile flight](media/profile.mp4) · [Mountain flight](media/ridge.png) · [Bird close-up](media/profile.png) · [Coastal shadows](media/shadows.png)

![The trogon and its companions flying through mist](media/rays.png)

[Compare the same forest view with enhanced shafts disabled](media/rays-off.png)

## Image quality

Compare [the original procedural trees](media/broadleaf-before.png) with [their new branching structure](media/broadleaf.png) or [fast mode](media/broadleaf-fast.png). The three captures share lighting and camera position.

Compare the four imported tree models [before](media/trees-before.png) and [after](media/trees.png) the foliage rebuild. The [tree guide](TREES.md) lists the geometry and texture costs. On the beach, compare [low sea mist](media/profile-native.png) with [the same view without mist](media/coast-no-fog.png). Both views retain distance haze.

Compare the same flight at 1280 × 720 with the same camera and seed.

| View | Earlier FXAA and lighting | Current default |
| --- | --- | --- |
| Wing markings, eye and foam | [Coast before](media/profile-before.png) | [Coast now](media/profile-native.png) |
| Canopy and distant flock | [Forest before](media/forest-before.png) | [Forest now](media/rays.png) |

Watch [the same two seconds side by side](media/aa-comparison.mp4). The left side uses [spatial AA with 4× MSAA](media/broadleaf.mp4). The right side uses [full-scene temporal AA with 4× MSAA](media/temporal.mp4). Both flights use the same camera, birds and atmosphere filter at 960 × 540 and 24 fps.

The default `-aa taa4x` combines four geometry samples per pixel with TrogonEngine’s eight-position temporal filter. The first frame of a flight or camera cut uses a centred spatial sample, so a single PNG cannot show accumulation. Watch fine leaves against the mist and the wing tips in motion. Fast independent movement can still leave short trails.

Use `-aa taa` for temporal AA with one geometry sample. The software backend chooses this automatically for `taa4x`. Use `-aa quality` or `-aa spatial` to disable scene history with four or one geometry samples respectively on Vulkan. Other choices are `fxaa`, `msaa4x`, `auto` and `off`. The `-fast` and `-supersample` modes still default to `fxaa` and `off`.

The default atmosphere filter smooths light shafts and mist across matching depths, then reuses fog from the previous camera position. Compare [unfiltered mist](media/air-unfiltered.png) with [filtered mist](media/rays.png) in the gap between the trees. A single PNG shows the spatial filter. The [spatial AA clip](media/broadleaf.mp4) uses temporal accumulation for fog alone. Use `-no-air-filter` for the original sampling. The filter stays off with `-fast`, `-full-atmosphere` and `-supersample`.

Native 4× MSAA lets leaves and distant mist share a pixel. Compare the palm fronds below the red bird with [one fog depth](media/air-before.png) and [separate foreground and background fog](media/air-unfiltered.png). Use `-no-sample-air` to disable this treatment. It works with both the default half-resolution fog and `-full-atmosphere`.

The separate `-no-coverage` flag keeps MSAA with [whole-pixel leaf masks](media/coverage-before.png). Use `CANOPY_NO_AIR_FILTER=1`, `CANOPY_NO_SAMPLE_AIR=1` or `CANOPY_NO_COVERAGE=1` to isolate each change in `BenchmarkFlightFrame`.

The [1080p profile](media/profile.png) uses `-supersample`. TrogonEngine computes four independent colours and depths for each output pixel. This costs substantially more memory and shading time. It defaults to no additional AA. Use `-fast` separately for reduced resolution and FXAA. An explicit `-aa` overrides either default.

```sh
go run . -offline -coast -profile -time .35 -width 1920 -height 1080 -supersample -png trogon.png
go run . -offline -time 2 -aa spatial
```

## Earlier captures

[Shadows on waves](media/shadows.mp4) · [Forest light](media/rays.mp4)

[Earlier flight through the forest](media/trees.mp4) · [Tree models and credits](TREES.md) · [Earlier forest with camera effects](media/motion.mp4) · [Longer flight without camera effects](media/flight.mp4) · [Wingbeat in profile](media/plumage.mp4) · [Feather detail](media/plumage.png) · [Coast still](media/coast.png) · [Mountain still](media/mountain.png) · [Earlier coastal flight with the previous models](media/coast.mp4)

![A trogon gliding through the mixed forest](media/forest.png)

Four CC0 trees from Poly Haven grow alongside the procedural broadleaf trees and palms. Use `-no-imported-trees` to fly the same route with the original forest. These older captures document previous models and lighting settings.

## Birds and their shadows

Press C to watch the trogon turn its head and draw its wingtips back on the upstroke. The head and body use smooth cross sections with short overlapping feathers on the crown and back. The wings have dark primary feathers, fine bars on the inner feathers, and a pale underside. Watch the striped outer tail feathers roll into view as the bird banks. The palette takes inspiration from a [collared trogon photographed by Luciano Moura](https://www.wikiaves.com.br/6894780). The demo generates the geometry and markings and uses the engine’s plumage lighting.

The detailed model uses seven moving parts and shares mirrored wing meshes. The six closest companions share two sets of wing and tail meshes, with long forked tails or rounded fans. The colours and proportions are stylized.

```sh
go run . -offline -coast -profile
go run . -offline -coast -time 2
go run . -offline -overhead -midday
```

On the coast, look down and to the right of the trogon at two seconds. The wings cast a moving silhouette across the waves. Over the forest the shadow can land behind the chase camera or break up across leaves. Press B and H for a clearer view. The initial terrain selects the coastal lighting and camera height for the flight. The high camera and lighting switches are session settings.

## Explore

```sh
# Follow the Brazilian shoreline with swells and breaking surf
go run . -coast -offline

# Inspect a frame without ambient occlusion, leaving volumetric fog enabled
go run . -offline -no-ao -time 2 -png no-ao.png

# Fly a different forest with more birds
go run . -seed 56 -birds 320 -autosave

# Continue using only locally available terrain
go run . -resume -offline

# Start 4,518 metres north of the default coordinates near a tile boundary
go run . -heading 0 -distance 4518

# Pick a starting latitude, longitude and bearing in degrees clockwise from north
go run . -lat -23.282192225 -lon -45.043087006 -heading 8
```

The route follows a great circle with a winding local clearing. Steering stays within 3.1 metres of its centre. The demo has no free navigation, tree collision simulation or ecosystem simulation. Companion birds follow nine animated formations. Vegetation is planted procedurally on positive elevations, even where real land cover differs. The engine displaces a moving ocean grid with eight directional waves. Local terrain heights drive the colour of shallow water and the placement of surf. Reflections use the sky and sun. Forest composition, weather and waterways are artistic choices. Terrain uses geographic elevations with optional procedural ridge detail beyond the flight corridor.

### Mountain terrain and weather

The [enhanced ridges](media/mountain.png) and [measured terrain](media/measured.png) use the same camera and elevation tile. The engine adds relief in two bands with 285 m and 96 m spacing. This varies the heights and silhouettes of distant peaks. The 86 m on either side of the flight path and low coastal terrain keep the original elevation samples. The shader projects rock strata along two vertical planes to keep cliff detail visible. Mountain trees follow the triangle under each root, with shorter trees on steep slopes and exposed rock on cliffs. The automatic camera rises above the trees to expose the skyline.

```sh
go run . -offline -time 9.5
go run . -offline -time 9.5 -measured-terrain
```

The cloud bank drifts between 1,033 and 1,146 metres. Four local wind corridors follow the clearing. Tree trunks bend, crowns sway and fronds flex in the same wind that moves the mist. Use `-no-wind` to stop vegetation movement and cloud drift. Ocean waves animate independently.

Use `-cloud-shadows` to let the moving bank shade mountains, trees, birds, waves and sunlit mist. Both `-no-clouds` and `-no-shadows` override it. The effect varies with the sun angle and the cloud cover along the route.

### Compare the lighting

| Scene | Default | Disable one feature |
| --- | --- | --- |
| Under the canopy | [All effects](media/ao-on.png) | [`-no-ao`](media/ao-off.png) · [`-no-shadows`](media/shadows-off.png) · [`-no-wind`](media/wind-off.png) · [`-no-fog`](media/fog-off.png) |
| Above the valley | [Cloud bank](media/mountain.png) | [`-no-clouds`](media/clouds-off.png) |

The engine renders three 1,536-pixel sun shadow maps out to 96 metres, plus screen-space ambient occlusion and contact shadows. TrogonEngine supplies the sky, distance haze, moving clouds and volumetric mist through `render.HumidAtmosphere` inland and `render.CoastalAtmosphere` on coastal starts. The flight passes ground height, time, wind and world origin to the engine. Mist uses up to 24 samples per ray inland with enhanced shafts and 18 on the coast. The coastal mist stays at sea level when the camera crosses the shore. Clouds use up to 16. The renderer checks shadow maps along the view ray and estimates light lost on the path towards the sun. A green tint near the ground approximates reflected light. Use `-no-rays` to disable the enhanced shafts or `-full-atmosphere` to disable the depth-aware half-resolution pass. Use `-no-fog` to disable local mist and `-no-haze` to remove distance haze. Combine both to disable both layers.

### Continuous terrain streaming

The route has no programmed end distance. Longitude wraps at the date line. The Earth is finite and a great circle eventually returns to its starting area. Routes that approach the poles can reach the Web Mercator limit near 85.05 degrees. Choose another heading there.

A worker reads zoom-12 Terrarium PNGs. It combines four neighbouring elevation samples in metres, including neighbours across tile edges. Native samples are about 35 metres apart at the starting latitude. The nearby 8-metre grid interpolates these measurements. The mountain mesh extends roughly 2 km ahead and 520 metres behind the start of each window. It uses an 8-metre grid under the forest, with columns widening to 16 metres beyond 640 metres on either side. Finer sampling interpolates existing measurements.

Each Brazilian starting tile ships in the executable. The worker keeps 16 decoded tiles in memory. It caches up to 128 downloads under the user cache directory in `canopy-flight/terrain`. Choose a dedicated directory with `-cache DIR` or disable disk caching with `-cache=""`. Each online request to the public AWS bucket identifies a geographic tile. Offline mode uses the bundled tiles and downloaded files. Missing coverage can stop a flight before the visible boundary because distant ridges need data ahead. The worker retries transient network failures while the flight uses its remaining buffer. Startup and capture time out if the next required section stays unavailable.

### Rendering cost

Use `-fast` for a 75% scene resolution along each axis, two 768-pixel shadow maps out to 62 metres, 13 mist samples, 10 cloud samples and a reduced camera blur budget. Procedural palms and broadleaf trees use their reduced meshes at all distances in this mode. The first transition for imported trees and the understory moves to 24–39 metres inland and 54–73 metres in low coastal sections. The renderer separates off-camera rigid casters so they can shadow the view without drawing into the camera depth or colour passes.

Measure a warmed flight at 960 × 540 with synchronous readback. Both commands use the same 12 poses per scene. Set `CANOPY_AA=fxaa` to compare antialiasing at native resolution or `CANOPY_FULL_AIR=1` to measure full-resolution atmosphere.

```sh
GOD3_GFX_BACKEND=vulkan go test -run '^$' -bench BenchmarkFlightFrame -benchtime=12x .
CANOPY_FAST=1 GOD3_GFX_BACKEND=vulkan go test -run '^$' -bench BenchmarkFlightFrame -benchtime=12x .
```

- The generator paints two 512 × 512 textures at startup for broadleaf branches and palm fronds. With grouping enabled it also paints two hillside tree profiles, one with a broad crown and one with layered branches. The two branch textures pack leaf slopes, pigment and cutout coverage into one sample. Light follows the fold of each leaf. Distant hillside profiles keep their baked colours. The depth and colour passes use the same alpha threshold. Each smaller mip level averages leaf colours by coverage and protects the cutout silhouettes.
- Nearby procedural broadleaf trees use `render.BroadleafTree` with 28–36 clusters and four curved sprays per cluster. The reduced meshes retain the same branch tips and use one spray per cluster. Grouped crowns use 21 simpler sprays. Trunks use tapered cross sections, with smooth normals and procedural bark. The renderer shares these meshes across trees. Individual leaves add no simulation objects. Overlapping fronds still cost pixel work.
- TrogonEngine’s `StripWindow` keeps 14 sections of 32 metres loaded, six behind the bird, the current section and seven ahead. Terrain and vegetation use the same 185-metre draw range in both directions. The extra coverage costs memory and keeps the beach and palms in view when the side camera looks back along the route. A bounded channel queues up to four more generated sections. The render thread uploads new terrain and retires old meshes.
- Each section is a renderer cell with its own spatial indices. The first transition uses `StaticCell.PivotLOD` to blend individual trees at 39–54 metres from their origins inland and 70–91 metres in low coastal sections. The longer coastal range keeps shoreline plants visible across the water. The switch to grouped crowns still uses the section bounds at 95–117 metres. Sections fade out at 142–166 metres. A spatially indexed layer extends the canopy across the slopes and coast up to 718 metres ahead and 480 metres behind. The renderer uses `AppendStaticRange` to skip tree groups outside the moving window before copying them to the frame. Each distant hillside tree shares an 8-triangle mesh with three intersecting sheets and a tilted upper layer. The cutouts can still look flat at grazing angles. Open beaches retain distant palm trunks. Use `-individual-trees` to disable grouping and the extra clusters. The crossfades can show a fine dither pattern. The thresholds are identical in both directions so saved flights can reproduce the same level. Camera-relative translations keep the geometry close to the origin as double-precision route distance grows.
- The bird material uses TrogonEngine’s `plumage.wgsl` for sky reflections, highlights along the feathers and backlighting through thin edges. Press C to change the viewing angle. The trogon and companions up to 58 metres ahead cast shadows when the receiver is within the active shadow range. Birds farther ahead still receive shadows.
- Nearby birds animate seven parts. Birds farther than 32 metres ahead use one instance selected from 13 wing poses. Formation motion is calculated once per group.
- The renderer can still spend substantial time on dense close-up geometry. Compare frame times on the actual target GPU. Each supplied video uses fixed timesteps and does not measure interactive performance.

## Capture and verify

```sh
go test ./...
go test -race ./...
go vet ./...
go run . -offline -time 10 -png ridge.png
go run . -offline -width 960 -height 540 -fps 24 -frames 300 -output frames
ffmpeg -framerate 24 -i frames/%05d.png -c:v libx264 -crf 20 -pix_fmt yuv420p flight.mp4
```

Capture requires a graphics backend and refuses to overwrite existing PNG or MP4 files. Use a fresh frame directory. Set `GOD3_GFX_BACKEND=vulkan` to select Vulkan explicitly. Tests cover geographic coordinates, ridge and crown stability, tree roots on both halves of the mountain grid, cache limits, saves, the coastal route and streaming over 50 sections using a validating software device.

See [terrain sources and credits](TERRAIN.md).
