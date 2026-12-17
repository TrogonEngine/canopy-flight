# Trees in Canopy Flight

![Four trees rendered in TrogonEngine](media/trees.png)

From left to right, the models are [Island Tree 01](https://polyhaven.com/a/island_tree_01), [Island Tree 02](https://polyhaven.com/a/island_tree_02), [Island Tree 03](https://polyhaven.com/a/island_tree_03) and [Tree Small 02](https://polyhaven.com/a/tree_small_02). Their original meshes and diffuse textures come from Poly Haven under [CC0](https://polyhaven.com/license). These are artistic additions to the Brazilian landscape. They do not represent a survey of local species.

The demo embeds the optimized files and uses the engine’s existing foliage lighting, wind, shadow and static cell systems. Run with `-no-imported-trees` to skip loading them and restore the procedural trees alone. The settings work on saved and offline flights.

## Rendering cost

| Model | Original triangles | Close triangles | Distant triangles |
| --- | ---: | ---: | ---: |
| Island Tree 01 | 1,599,403 | 1,833 | 12 |
| Island Tree 02 | 1,072,213 | 1,831 | 12 |
| Island Tree 03 | 2,085,320 | 1,834 | 12 |
| Tree Small 02 | 2,062,487 | 1,833 | 12 |

Each tree type shares its geometry and two 1024 × 1024 textures across all placements. All four use about 43 MiB of uncompressed texture data with mipmaps. The close mesh combines a simplified trunk with 32 clusters of foliage, each seen from three directions. Cross sections preserve gaps for light and movement, though some flat edges can show at close range. The distant mesh uses three double-sided views of the entire tree. The engine blends the two levels at 34–49 metres from each cell’s bounds. The distant models remain in the grouped forest until the cell fades away.

## Rebuilding the assets

The source checkout includes the bake scripts under `tools/trees`. Normal builds use the files already in `trees` and require no external art tools.

1. Download the four 1K glTF assets from the links above. Keep their glTF files, binary buffers and diffuse JPEGs together in a separate working directory. Use the original filenames listed in `tools/trees/SHA256SUMS`. Copy the three Python scripts there.
2. Verify the checksums. The bake was made with Blender 5.3, Python, NumPy, SciPy, Pillow and Numba. Run the following in the working directory.
3. Copy the resulting `.mesh` and `.png` files to `trees/`. Copy each trunk texture from `NAME_diff_1k.jpg` to `trees/NAME.jpg`. Run `go test ./...` from the demo directory.

```sh
blender -b --factory-startup -noaudio --python-exit-code 1 --python trunks.py
python3 bake.py island_tree_01 island_tree_02 island_tree_03 tree_small_02
```
