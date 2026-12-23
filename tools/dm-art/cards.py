"""Mogger Music - layers of the "zine" now-playing card (internal/thumb/zine).
Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3.

back<n>.jpg goes under the cover and the text, front<n>.webp (one prop) over the cover,
tape.webp holds the cover, paper.jpg is the texture of the text scraps, plato.jpg stands
in when a song has no cover. The bot draws everything else."""
import os,random
from zine import *
PROPS=[('plato',560,250,905,0,9,dict(con=1.8,mid=.54)),('cassette',235,235,900,-12,7,{}),('headphones',400,235,880,-14,8,dict(con=1.5,mid=.3)),('boombox',430,265,885,-6,8,{}),('platoSide',560,245,905,0,9,dict(con=1.8,mid=.54)),('cassette2',235,235,900,9,7,{})]
def back(i):
    seed=70+i*5;W,H=1920,1080;d=background(W,H,seed)
    d.alpha_composite(halftone(W,H,640,470,760,(70,64,57),17,seed))
    d.alpha_composite(splat(W,H,[560,690,600][i],[470,450,520][i],395,seed+1,RED))
    put(d,rot(sheet(news(520,420,seed+2),seed+2,rough=15,pad=28),[-10,8,-7][i]),[250,240,1000][i],[120,150,90][i],.6)
    put(d,rot(film(760,1+i,3),[8,-9,11][i]),1850,[130,90,160][i],.6)
    put(d,rot(cut('vinyl',560,seed=2+i,con=1.5,mid=.42),20+i*70),[1010,1000,1015][i],[560,430,520][i],.8)
    put(d,scribble('star',42,BONE,seed,6),[1070,1075,1070][i],[95,100,90][i],0)
    put(d,scribble(['x','zig','x'][i],[30,80,30][i],RED,seed,8),[1330,1330,1330][i],[1010,1015,1010][i],0)
    finish(d,seed,f'cards/back{i}.jpg',(1280,720))
def front(i):
    n,h,x,y,r,px,q=PROPS[i];d=Image.new('RGBA',(1920,1080))
    p=rot(sticker(cut(n,h,seed=90+i,**{'con':1.6,'mid':.42,**q}),px),r);sh=Image.new('RGBA',d.size,(4,3,3,255))
    a=Image.new('L',d.size);a.paste(p.split()[3],(int(x-p.width/2+10),int(y-p.height/2+14)));sh.putalpha(a.filter(ImageFilter.GaussianBlur(11)).point(lambda v:int(v*.65)))
    d.alpha_composite(sh);l=Image.new('RGBA',d.size);l.paste(p,(int(x-p.width/2),int(y-p.height/2)));d.alpha_composite(l)
    d=d.resize((1280,720),Image.LANCZOS);b=d.getbbox();d.crop((0,0,b[2],720)).save(f'cards/front{i}.webp',quality=86,method=6)
def extra():
    rot(tape(230,60,5,a=.86),-7).resize((172,60),Image.LANCZOS).save('cards/tape.webp',quality=88)
    n=noise(600,400,140,3);c=creases(600,400,9,12);g=.82+(n-.5)*.18+c*.5+nd.gaussian_filter(np.random.RandomState(1).randn(400,600),.7)*.07
    Image.fromarray((np.clip(g,0,1)*255).astype('uint8')).save('cards/paper.jpg',quality=88)
    d=base(900,33,960,450,400)
    put(d,sticker(cut('platoHP',900,seed=8,con=1.8,mid=.54),11),960,500,.7);d=d.crop((160,0,1760,900));finish(d,33,'cards/plato.jpg',(960,540))
def job(a): globals()[a[0]](*a[1:])
if __name__=='__main__':
    os.makedirs('cards',exist_ok=True)
    from multiprocessing import Pool
    with Pool(4) as p:p.map(job,[('back',i) for i in range(3)]+[('front',i) for i in range(len(PROPS))]+[('extra',)])
