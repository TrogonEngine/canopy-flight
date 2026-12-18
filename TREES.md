# Trees in Canopy Flight

## Procedural broadleaf trees

![Three broadleaf trees from the same forest seed](media/broadleaf.png)

[Previous trees](media/broadleaf-before.png) · [Fast mode](media/broadleaf-fast.png) · [Flight through the canopy](media/broadleaf.mp4)

Near the flight corridor, three shared models replace the radial crowns. Each trunk forks at several heights. Each branch carries four clusters of leaves that follow its growth direction. Light from the sky reaches the outer leaves more easily than the inner leaves. TrogonEngine estimates this shading once per mesh. The branches and leaves bend together in wind.

| Main branches | Leaf clusters | Close triangles | Reduced triangles |
| ---: | ---: | ---: | ---: |
| 7 | 28 | 2,048 | 352 |
| 8 | 32 | 2,308 | 398 |
| 9 | 36 | 2,568 | 444 |

The counts include wood and foliage. Each close cluster uses four curved sprays. The reduced model preserves the same twig tips with one folded spray per cluster. The leaf outlines come from a shared texture, so flat surfaces can still show when viewed edge-on. The flight uses the reduced meshes at all distances in `-fast` mode. Trees beyond the 14-metre planting strip on either side of the clearing use simpler crowns. Use `-no-imported-trees` to see the procedural forest on its own.

### Foliage and detail transitions

[Forest before](media/canopy-before.png) · [Forest now](media/rays.png) · [Shoreline](media/profile-native.png)

The branch texture stores the local slopes of each leaf across and along the blade. These tilt the lighting normal so that a spray catches highlights along individual folds. The shader reduces this effect between 16 and 48 metres. The same alpha channel controls coverage in the colour, depth and shadow passes. Hanging vines use a separate mesh with tapered stems and alternating leaves that bend in the wind.

The first detail transition follows each object's origin. Tree parts with the same origin switch together. The renderer can skip whole branches of the spatial index when all their origins fit in a single distance range. Only instances near a transition need individual blend weights. The close models still use cutouts and mixed levels can show a fine stipple.

In quality mode on Vulkan, the engine estimates each leaf edge from the alpha gradient. Halfway through a transition the detailed and reduced meshes each receive two of the four colour samples. Fog uses these depths to distinguish nearby leaves from bright mist in the gaps. Ambient occlusion still uses one depth per pixel.

To isolate the two MSAA options, compare the same view at `-offline -time 2 -no-air-filter` with [both features disabled](media/coverage-original.png), [leaf coverage alone](media/air-before.png), [fog sampling alone](media/coverage-before.png) and [both enabled](media/air-unfiltered.png). Use `-no-coverage` for whole-pixel leaf masks and `-no-sample-air` for one fog depth per pixel.

For this frame, the [supersampled reference](media/coverage-reference.png) uses `-supersample` to render at 2560 × 1440 and resolve to 1280 × 720. The table measures root mean square error across the PNG's RGB channels in 8-bit values. Lower values mean a closer match to this reference. This measures one still on Mesa's Vulkan software driver and leaves motion and frame time unmeasured.

| Region | Both off | Leaf coverage only | Fog sampling only | Both on |
| --- | ---: | ---: | ---: | ---: |
| Full frame | 6.465 | 6.180 | 6.398 | 5.908 |
| Leftmost 400 columns | 5.570 | 5.161 | 5.553 | 5.121 |

| Section | Normal transition | Fast transition |
| --- | ---: | ---: |
| Inland | 39–54 m | 24–39 m |
| Low coast | 70–91 m | 54–73 m |

These distances apply to the first transition, including the removal of small plants. Coastal sections use the terrain height at their starting centre, with the same 110 m threshold as the coastal horizon. The later transitions from trees to grouped crowns and from groups to open space use the bounds of a whole section.

## Imported trees

![Four trees rendered in TrogonEngine](media/trees.png)

From left to right, the models are [Island Tree 01](https://polyhaven.com/a/island_tree_01), [Island Tree 02](https://polyhaven.com/a/island_tree_02), [Island Tree 03](https://polyhaven.com/a/island_tree_03) and [Tree Small 02](https://polyhaven.com/a/tree_small_02). Their original meshes and diffuse textures come from Poly Haven under [CC0](https://polyhaven.com/license). These are artistic additions to the Brazilian landscape. They do not represent a survey of local species.

The demo embeds the optimized files and uses the engine’s existing foliage lighting, wind, shadow and static cell systems. Run with `-no-imported-trees` to skip loading them and restore the procedural trees alone. The settings work on saved and offline flights.

### Rendering cost

| Model | Original triangles | Close triangles | Distant triangles |
| --- | ---: | ---: | ---: |
| Island Tree 01 | 1,599,403 | 2,985 | 6 |
| Island Tree 02 | 1,072,213 | 2,983 | 6 |
| Island Tree 03 | 2,085,320 | 2,986 | 6 |
| Tree Small 02 | 2,062,487 | 2,985 | 6 |

Compare [the previous meshes](media/trees-before.png) with [the new meshes](media/trees.png). Each close tree combines a simplified trunk with 64 foliage clusters. The asset builder fits three curved surfaces to the leaf depths in each cluster. Each surface has a 3 × 3 vertex grid and a 128-pixel tile. TrogonEngine draws both sides using one set of triangle indices. The distant mesh uses three intersecting views of the whole tree. The trunk and leaves share an origin, so they fade together into the distant model. Individual surfaces can still show at grazing angles.

Each species shares one 2048 × 2048 foliage atlas and one 1024 × 1024 bark texture across its instances. All four species together use about 107 MiB of uncompressed RGBA texture data including mipmaps, up from 43 MiB. Use `-no-imported-trees` to skip this memory cost.

## Palms

[The beach flight](media/profile.mp4) shows the procedural palms. A close crown has 18 arching fronds with 19 pairs of folded leaflets each, for 684 leaflets and 2,736 triangles including the midribs. Each crown sits on a tapered, ringed trunk. The distant mesh uses 432 triangles with a cutout texture. Both meshes share the same seed so the tips line up during transitions. Use `-fast` to draw the lighter palm mesh at every distance.

## Rebuilding the assets

The source checkout includes the bake scripts under `tools/trees`. Normal builds use the files already in `trees` and require no external art tools.

1. Download the four 1K glTF assets from the links above. Keep their glTF files, binary buffers and diffuse JPEGs together in a separate working directory. Use the original filenames listed in `tools/trees/SHA256SUMS`. Copy the three Python scripts there.
2. Verify the checksums. The bake was made with Blender 5.3, Python, NumPy, SciPy, Pillow and Numba. Run the following in the working directory.
3. Copy the resulting `.mesh` and `.png` files to `trees/`. Copy each trunk texture from `NAME_diff_1k.jpg` to `trees/NAME.jpg`. Run `go test ./...` from the demo directory.

```sh
blender -b --factory-startup -noaudio --python-exit-code 1 --python trunks.py
python3 bake.py island_tree_01 island_tree_02 island_tree_03 tree_small_02
```
