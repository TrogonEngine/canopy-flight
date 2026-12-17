# Canopy Flight

Guide a trogon through a mountain rainforest in Brazil. The flight starts in the Serra do Mar, among palms, flowers and hanging vines. Leave the controls alone and the bird climbs above the canopy, follows the ridges and glides back into the trees. The default flock includes 135 other birds.

[Coastal profile flight](media/profile.mp4) · [Shadows on waves](media/shadows.mp4) · [Forest light](media/rays.mp4) · [Bird close-up](media/profile.png) · [Coastal shadows](media/shadows.png)

![The trogon and its companions flying through mist](media/rays.png)

[Compare the same forest view with enhanced shafts disabled](media/rays-off.png)

## Earlier captures

[Flight through the new trees](media/trees.mp4) · [Tree models and credits](TREES.md) · [Earlier forest with camera effects](media/motion.mp4) · [Longer flight without camera effects](media/flight.mp4) · [Wingbeat in profile](media/plumage.mp4) · [Feather detail](media/plumage.png) · [Coast still](media/coast.png) · [Mountain still](media/mountain.png) · [Earlier coastal flight with the previous models](media/coast.mp4)

![A trogon gliding through the mixed forest](media/forest.png)

Four CC0 trees from Poly Haven grow alongside the procedural broadleaf trees and palms. Use `-no-imported-trees` to fly the same route with the original forest. These older captures document previous models and lighting settings.

## Fly

On Linux x86-64, extract the binary archive and run `./canopy-flight` in a graphical session with a working Vulkan driver. Both starting elevation tiles and all models are built into the executable. Add `-offline` to prevent terrain downloads.

To build from this checkout, run the following in the canopy-flight directory.

```sh
go run .
```

The source uses Go 1.27.1 and the local TrogonEngine modules listed in [go.work](go.work). Keep this repository alongside the engine repositories. Use the local renderer and core with shadow-casting cell levels, ocean meshes, foliage lighting, wind, terrain relief, volumetric clouds and camera effects. A checkout of this repository alone needs those dependencies to build.

| Control | Action |
| --- | --- |
| A / D or left / right | Bank and steer within the clearing |
| W / S or up / down | Take control of altitude, from 5 to 62 metres above terrain |
| Space or left Shift | Boost from 9 to 18 metres per second |
| C | Cycle through the chase camera and two side views |
| B | Toggle the high chase camera |
| H | Toggle a higher sun angle |
| G | Toggle enhanced sun shafts when fog and sun shadows are on |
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

### Compare the lighting

| Scene | Default | Disable one feature |
| --- | --- | --- |
| Under the canopy | [All effects](media/ao-on.png) | [`-no-ao`](media/ao-off.png) · [`-no-shadows`](media/shadows-off.png) · [`-no-wind`](media/wind-off.png) · [`-no-fog`](media/fog-off.png) |
| Above the valley | [Cloud bank](media/mountain.png) | [`-no-clouds`](media/clouds-off.png) |

The engine renders three 1,024-pixel sun shadow maps out to 96 metres, plus screen-space ambient occlusion and contact shadows. TrogonEngine supplies the sky, distance haze, moving clouds and volumetric mist through its reusable `render.HumidAtmosphere` profile. The flight passes ground height, time, wind and world origin to the engine. Mist uses up to 24 samples per ray with enhanced shafts. Clouds use up to 16. The renderer checks shadow maps along the view ray and estimates light lost on the path towards the sun. A green tint near the ground approximates reflected light. Use `-no-rays` to disable the enhanced shafts or `-full-atmosphere` to disable the depth-aware half-resolution pass. Distance haze remains when `-no-fog` disables local mist.

### Continuous terrain streaming

The route has no programmed end distance. Longitude wraps at the date line. The Earth is finite and a great circle eventually returns to its starting area. Routes that approach the poles can reach the Web Mercator limit near 85.05 degrees. Choose another heading there.

A worker reads zoom-12 Terrarium PNGs. It combines four neighbouring elevation samples in metres, including neighbours across tile edges. Native samples are about 35 metres apart at the starting latitude. The nearby 8-metre grid interpolates these measurements. The mountain mesh extends roughly 2 km ahead and 520 metres behind the start of each window. It uses an 8-metre grid under the forest, with columns widening to 16 metres beyond 640 metres on either side. Finer sampling interpolates existing measurements.

Each Brazilian starting tile ships in the executable. The worker keeps 16 decoded tiles in memory. It caches up to 128 downloads under the user cache directory in `canopy-flight/terrain`. Choose a dedicated directory with `-cache DIR` or disable disk caching with `-cache=""`. Each online request to the public AWS bucket identifies a geographic tile. Offline mode uses the bundled tiles and downloaded files. Missing coverage can stop a flight before the visible boundary because distant ridges need data ahead. The worker retries transient network failures while the flight uses its remaining buffer. Startup and capture time out if the next required section stays unavailable.

### Rendering cost

Use `-fast` for a 75% scene resolution along each axis, two 768-pixel shadow maps out to 62 metres, 13 mist samples, 10 cloud samples and a reduced camera blur budget. The first tree transition moves to 20–36 metres. The renderer separates off-camera rigid casters so they can shadow the view without drawing into the camera depth or colour passes.

Measure a warmed flight at 960 × 540 with synchronous readback. Both commands use the same 12 poses per scene. Set `CANOPY_FULL_AIR=1` to measure full-resolution atmosphere.

```sh
GOD3_GFX_BACKEND=vulkan go test -run '^$' -bench BenchmarkFlightFrame -benchtime=12x .
CANOPY_FAST=1 GOD3_GFX_BACKEND=vulkan go test -run '^$' -bench BenchmarkFlightFrame -benchtime=12x .
```

- The generator paints two 512 × 512 textures at startup for broadleaf branches and palm fronds. With grouping enabled it also paints two hillside tree profiles, one with a broad crown and one with layered branches. The textures include stems, leaf veins and transparent gaps. The depth and colour passes use the same alpha threshold. Each smaller mip level averages leaf colours by coverage and protects the cutout silhouettes.
- Nearby procedural crowns use 54 curved sprays and distant crowns use 21 simpler sprays. Trunks use tapered cross sections, with smooth normals and procedural bark. The renderer shares these meshes across trees. Individual leaves add no simulation objects. Overlapping fronds still cost pixel work.
- TrogonEngine’s `StripWindow` keeps 14 sections of 32 metres loaded, six behind the bird, the current section and seven ahead. Terrain and vegetation use the same 185-metre draw range in both directions. The extra coverage costs memory and keeps the beach and palms in view when the side camera looks back along the route. A bounded channel queues up to four more generated sections. The render thread uploads new terrain and retires old meshes.
- Each section is a renderer cell with its own spatial indices. The renderer blends to simpler trees at 34–49 metres from each section’s bounds and to grouped crowns at 95–117 metres. Sections fade out at 142–166 metres. A spatially indexed layer extends the canopy across the slopes and coast up to 718 metres ahead and 480 metres behind. The renderer uses `AppendStaticRange` to skip tree groups outside the moving window before copying them to the frame. Each distant hillside tree shares a 16-triangle mesh with three intersecting sheets and a tilted upper layer. The cutouts can still look flat at grazing angles. Open beaches retain distant palm trunks. Use `-individual-trees` to disable grouping and the extra clusters. The crossfades can show a fine dither pattern. The thresholds are identical in both directions so saved flights can reproduce the same level. Camera-relative translations keep the geometry close to the origin as double-precision route distance grows.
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

Capture requires a graphics backend and refuses to overwrite PNGs. Use a fresh frame directory. Set `GOD3_GFX_BACKEND=vulkan` to select Vulkan explicitly. Tests cover geographic coordinates, ridge and crown stability, tree roots on both halves of the mountain grid, cache limits, saves, the coastal route and streaming over 50 sections using a validating software device.

See [terrain sources and credits](TERRAIN.md).
