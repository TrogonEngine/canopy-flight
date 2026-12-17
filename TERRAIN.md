# Terrain sources and credits

[Mapzen Terrain Tiles on AWS](https://registry.opendata.aws/terrain-tiles/) provide geographic elevation. The bundled Brazilian [mountain tile 12/1535/2320](https://s3.amazonaws.com/elevation-tiles-prod/terrarium/12/1535/2320.png) and [coastal tile 12/1535/2323](https://s3.amazonaws.com/elevation-tiles-prod/terrarium/12/1535/2323.png) were retrieved on 2026-12-17. The renderer decodes, interpolates and triangulates the heights. The project generates the birds, trees, lighting and atmosphere independently. Distant ridge relief is procedural. Use `-measured-terrain` to disable it.

The U.S. Geological Survey supplies global SRTM and GMTED2010 data and U.S. 3DEP. NOAA supplies ETOPO1. Additional tiles can include data from regional providers. See the [full provider attribution and terms](https://github.com/tilezen/joerd/blob/master/docs/attribution.md) and [source details](https://github.com/tilezen/joerd/blob/master/docs/data-sources.md).

| Coverage | Provider credits |
| --- | --- |
| ArcticDEM | DigitalGlobe, Inc. imagery, supported by U.S. National Science Foundation grants 1043681, 1559691 and 1542736 |
| Australia | Commonwealth of Australia © 2017, Geoscience Australia |
| Austria | © offene Daten Österreichs, Austrian DGM |
| Canada | Information provided under Canada’s Open Government Licence |
| Europe | EU-DEM, European Union funding and Copernicus data |
| Mexico | INEGI, 2016 continental relief |
| New Zealand | Crown copyright © 2011, New Zealand Government and Land Information New Zealand, all rights reserved |
| Norway | © Kartverket |
| United Kingdom | Environment Agency © 2015, copyright and database rights reserved |
