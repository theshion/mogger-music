# Pictures of the private chat

`props.html` models the props in three.js and renders them and the statues as cut-outs,
`zine.py` turns the cut-outs into collages, `cards.py`
draws the layers of the "zine" now-playing card. All art is made here; the outside parts are:

- statues "Plato" and "Athena" from [Three D Scans](https://threedscans.com) (not copyrighted),
  in the reduced versions of [keijiro/ThreeDScans](https://github.com/keijiro/ThreeDScans)
- fonts from Fontsource: Anton, Rubik Dirt, Rubik Distressed (SIL OFL 1.1),
  Special Elite, Permanent Marker (Apache 2.0)

```bash
npm i three playwright @fontsource/{anton,rubik-dirt,rubik-distressed,special-elite,permanent-marker}
pip install numpy scipy pillow
mkdir -p models   # Plato and Athena: .fbx, _normals.png, _occlusion.png
node props.js && python3 zine.py && python3 cards.py
cp out/*.jpg ../../internal/thumb/dm/ && cp cards/* ../../internal/thumb/zine/
```
