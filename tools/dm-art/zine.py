"""Mogger Music - draws the private chat pictures (internal/thumb/dm). See README.md here.
Part of Mogger Music, a modified TgMusicBot. Licensed under GNU GPL v3."""
import sys,math,random,numpy as np
from PIL import Image,ImageDraw,ImageFont,ImageFilter,ImageOps,ImageChops
from scipy import ndimage as nd
BONE=(221,209,186);INK=(17,15,15);RED=(232,44,30)
F='node_modules/@fontsource/%s/files/%s-latin-400-normal.woff'
def font(n,s): return ImageFont.truetype(F%(n,n),int(s))
def noise(w,h,sc,seed,oct=4):
    r=np.random.RandomState(seed);o=np.zeros((h,w));a=1;t=0
    for i in range(oct):
        s=max(1.0,sc/2**i);g=r.rand(int(h/s)+3,int(w/s)+3)
        z=nd.zoom(g,s,order=1)[:h,:w] if s>1 else r.rand(h,w)
        if z.shape!=(h,w): z=np.pad(z,((0,h-z.shape[0]),(0,w-z.shape[1])),mode='edge')
        o+=z*a;t+=a;a*=.55
    return o/t
def tone(g,lo=INK,hi=BONE):
    g=np.clip(g,0,1)[...,None];return np.array(lo)*(1-g)+np.array(hi)*g
def im(a,al=None):
    i=Image.fromarray(np.clip(a,0,255).astype('uint8')).convert('RGBA')
    if al is not None:i.putalpha(Image.fromarray((np.clip(al,0,1)*255).astype('uint8')))
    return i
def xerox(img,seed=1,con=1.7,mid=.5,lo=INK,hi=BONE,grit=.34):
    """photocopy look: hard contrast, toner grain, dropouts"""
    a=np.asarray(img.convert('RGBA')).astype(float)/255;g=a[...,:3].mean(2);al=a[...,3];h,w=g.shape
    g=g+1.1*(g-nd.gaussian_filter(g,6))                      # over-sharpened like a copier
    g=(g-mid)*con+.5
    r=np.random.RandomState(seed);g+=nd.gaussian_filter(r.randn(h,w),.75)*grit*.62
    d=noise(w,h,60,seed+3);g+=(d-.5)*.35
    sp=nd.gaussian_filter((r.rand(h,w)>.9988).astype(float),.8)*3;g=np.where(sp>.4,1-np.round(np.clip(g,0,1)),g)
    return im(tone(g,lo,hi),al)
def paper(w,h,seed,col=BONE,dark=.0):
    n=noise(w,h,140,seed);f=np.random.RandomState(seed).randn(h,w)
    c=creases(w,h,seed+5)
    g=1+(n-.5)*.22+nd.gaussian_filter(f,.7)*.07+c*.5-dark
    return im(np.array(col)*np.clip(g,0,1.25)[...,None])
def creases(w,h,seed,n=9):
    r=random.Random(seed);o=np.zeros((h,w));yy,xx=np.mgrid[0:h,0:w]
    wob=(noise(w,h,90,seed,3)-.5)*70
    for _ in range(n):
        a=r.uniform(0,math.pi);d=(xx-r.uniform(0,w))*math.cos(a)+(yy-r.uniform(0,h))*math.sin(a)+wob*r.uniform(.3,1)
        k=r.uniform(.06,.2);o+=k*np.exp(-(d/2.2)**2)-k*.9*np.exp(-((d-5)/5)**2)+np.where(d>0,1,-1)*k*.16*np.exp(-np.abs(d)/90)
    return o
def torn(w,h,seed,rough=13,pad=26):
    """alpha of a torn sheet + the white fibre edge"""
    yy,xx=np.mgrid[0:h,0:w];d=np.minimum(np.minimum(xx,w-1-xx),np.minimum(yy,h-1-yy)).astype(float)
    n=(noise(w,h,70,seed,5)-.5)*rough*5+(noise(w,h,9,seed+1,3)-.5)*rough*1.3
    e=d-pad+n;return np.clip(e+.5,0,1),np.clip((e-3-6*noise(w,h,30,seed+2))/2,0,1)
def sheet(content,seed,edge=(243,236,220),rough=11,pad=22):
    c=content.convert('RGBA');w,h=c.size;o,i=torn(w,h,seed,rough,pad)
    a=np.asarray(c).astype(float);f=np.random.RandomState(seed).randn(h,w)*9
    rgb=a[...,:3]*i[...,None]+(np.array(edge)+f[...,None])*(1-i[...,None]);return im(rgb,o)
def rot(i,d): return i.rotate(d,Image.BICUBIC,expand=True)
def sticker(i,px,col=BONE):
    p=px+6;b=Image.new('RGBA',(i.width+2*p,i.height+2*p));b.paste(i,(p,p),i)
    al=np.asarray(b.split()[3]);d=nd.distance_transform_edt(al<128);wob=(noise(b.width,b.height,40,7)-.5)*px*.9
    m=np.clip(px+wob-d+.5,0,1);base=im(np.ones((b.height,b.width,1))*np.array(col)+np.random.RandomState(3).randn(b.height,b.width,1)*7,m)
    base.alpha_composite(b);return base
def put(dst,i,x,y,sh=.6,off=(10,14),bl=11,anchor='c'):
    if anchor=='c': x-=i.width/2;y-=i.height/2
    x,y=int(x),int(y)
    if sh:
        s=Image.new('L',dst.size,0);s.paste(i.split()[3],(x+off[0],y+off[1]));s=s.filter(ImageFilter.GaussianBlur(bl)).point(lambda v:int(v*sh))
        dst.paste((4,3,3,255),(0,0),s)
    l=Image.new('RGBA',dst.size);l.paste(i,(x,y));dst.alpha_composite(l)
def cut(n,h=None,**k):
    i=Image.open(f'cut/{n}.png').convert('RGBA');i=i.crop(i.getbbox())
    if h:i=i.resize((round(i.width*h/i.height),round(h)),Image.LANCZOS)
    return xerox(i,**k) if k.pop('x',True) else i
def rough_text(txt,f,col,seed=1,pad=20,eat=.42):
    x0,y0,x1,y1=f.getbbox(txt);w,h=x1-x0+2*pad,y1-y0+2*pad;m=Image.new('L',(w,h));ImageDraw.Draw(m).text((pad-x0,pad-y0),txt,font=f,fill=255)
    a=np.asarray(m)/255.;n=noise(w,h,5,seed,3);a=a*np.clip((n-eat+.16)*9,0,1);return im(np.ones((h,w,1))*np.array(col),a)
def scribble(kind,s,col,seed=1,wd=5):
    r=random.Random(seed);i=Image.new('RGBA',(s*2,s*2));d=ImageDraw.Draw(i);c=s
    def line(p,k=1):
        q=[]
        for (a,b),(e,f) in zip(p,p[1:]):
            for t in range(13):q.append((a+(e-a)*t/12+r.uniform(-1,1)*k+math.sin(t*.5)*k,b+(f-b)*t/12+r.uniform(-1,1)*k))
        for a,b in zip(q,q[1:]):
            w=wd*r.uniform(.7,1.25);d.line([a,b],fill=col,width=max(1,round(w)))
            d.ellipse([b[0]-w/2,b[1]-w/2,b[0]+w/2,b[1]+w/2],fill=col)
    if kind=='star':
        for k in range(2):
            o=r.uniform(-.12,.12);line([(c+math.cos(-math.pi/2+o+j*4*math.pi/5)*s*.8*r.uniform(.92,1.05),c+math.sin(-math.pi/2+o+j*4*math.pi/5)*s*.8*r.uniform(.92,1.05)) for j in range(6)],s*.012)
    if kind=='x':
        for k in range(2):line([(c-s*.6,c-s*.6),(c+s*.6+r.uniform(-5,5),c+s*.6)],2);line([(c+s*.6,c-s*.62),(c-s*.6,c+s*.6)],2)
    if kind=='ring':
        for k in range(3):line([(c+math.cos(j/6+k)*s*(.88+.03*k),c+math.sin(j/6+k)*s*.5*(1+.04*k)) for j in range(40)],.5)
    if kind=='arrow':
        line([(c-s*.8,c+s*.35),(c-s*.3,c-s*.1),(c+s*.2,c-s*.18),(c+s*.75,c+s*.05)],2);line([(c+s*.4,c-s*.25),(c+s*.75,c+s*.05),(c+s*.38,c+s*.3)],2)
    if kind=='zig':
        line([(c-s*.9+j*s*.15,c+(-1)**j*s*.14*r.uniform(.7,1.2)) for j in range(13)],1)
    return i
def label(txt,seed,size=34,fnt='special-elite',col=BONE,ink=INK):
    f=font(fnt,size);L=txt.split('\n');w=max(f.getlength(t) for t in L);h=len(L)*size*1.28;p=paper(int(w+96),int(h+74),seed,col)
    d=ImageDraw.Draw(p)
    for j,t in enumerate(L):
        x=50
        for ch in t: d.text((x,40+j*size*1.28+random.Random(seed*31+j*7+int(x)).uniform(-1.6,1.6)),ch,font=f,fill=ink);x+=f.getlength(ch)
    return sheet(p,seed,rough=6,pad=15)
def tape(w,h,seed,col=(196,182,150),a=.82):
    g=1+(noise(w,h,40,seed)-.5)*.3+np.random.RandomState(seed).randn(h,w)*.04;xx=np.arange(w)[None]*np.ones((h,1));z=6*np.abs(((np.arange(h)/9)%1)-.5)[:,None]
    m=np.clip(xx-z,0,1)*np.clip(w-1-xx-z,0,1);return im(np.array(col)*g[...,None],m*a)
def film(h,seed,n=4):
    fw,fh=250,190;w=fw+110;H=n*(fh+26)+20;i=Image.new('RGBA',(w,H),(12,11,11,255));d=ImageDraw.Draw(i)
    for y in range(8,H,34):
        for x in(12,w-34):d.rounded_rectangle([x,y,x+22,y+18],5,fill=BONE)
    r=random.Random(seed)
    for k in range(n):
        g=np.zeros((fh,fw));yy,xx=np.mgrid[0:fh,0:fw];q=noise(fw,fh,60,seed+k)
        t=(k+seed)%4
        if t==0: g=.75-yy/fh*.5+q*.3;g[np.hypot(xx-170,yy-55)<24]=1;sk=[r.randint(60,120) for _ in range(12)];g[yy>np.repeat(sk,fw//12+1)[:fw]]=.04;g[(yy>95)&(((xx//6+yy//8*7)%11)==0)]=.8*(yy>95)[(yy>95)&(((xx//6+yy//8*7)%11)==0)]
        if t==1: a=np.arctan2(yy-150,xx-120);g=.35+.5*(np.sin(a*26)>0)*(yy<150)+q*.15;g[yy>150]=.05
        if t==2: b=np.abs(np.sin(np.arange(fw)*.13)*np.sin(np.arange(fw)*.031))*80+4;g=np.where((np.abs(yy-95)<b)&(xx%7<4),.95,.08)
        if t==3: g=.2+.75*(((np.hypot(xx-125,yy-95)/13).astype(int))%2)+q*.1
        i.paste(xerox(im(np.repeat(g[...,None]*255,3,2)),seed+k,con=1.3),(55,14+k*(fh+26)))
    s=h/H;return i.resize((round(w*s),round(h)),Image.LANCZOS)
def barcode(w,h,seed,col=INK):
    i=Image.new('RGBA',(w,h));d=ImageDraw.Draw(i);r=random.Random(seed);x=0
    while x<w: k=r.choice([2,3,3,5,8]);d.rectangle([x,0,x+k,h],fill=col);x+=k+r.choice([3,4,6])
    return i
def news(w,h,seed,size=19,col=BONE):
    p=paper(w,h,seed,col);d=ImageDraw.Draw(p);r=random.Random(seed);f=font('special-elite',size);b=font('anton',size*2.7)
    W='volume loud bass drop skip queue night voice chat again louder record side needle groove play tape rewind static signal neighbours called twice nobody left the song kept going until morning they asked for one more'.split()
    d.text((34,24),r.choice(['TURN IT UP','NOBODY LEFT THE VC','ONE MORE SONG']),font=b,fill=INK);y=24+size*3.6
    while y<h:
        for x0 in range(34,w,230):
            t=''
            while f.getlength(t)<195:t+=r.choice(W)+' '
            d.text((x0,y),t[:-6],font=f,fill=(50,45,42))
        y+=size*1.2
    return p
def wave(w,h,seed,col,n=70):
    i=Image.new('RGBA',(w,h));d=ImageDraw.Draw(i);r=random.Random(seed);s=w/n
    for k in range(n):
        v=max(.05,abs(math.sin(k*.33+seed)*math.sin(k*.09+1)))*r.uniform(.55,1);d.rounded_rectangle([k*s,h/2-v*h/2,k*s+s*.46,h/2+v*h/2],s*.2,fill=col)
    return i
def halftone(w,h,cx,cy,R,col,step=15,seed=1):
    k=2;i=Image.new('L',(w*k,h*k));d=ImageDraw.Draw(i);a=.42
    for u in range(-w//step,2*w//step):
        for v in range(-w//step,2*w//step):
            x=u*step*math.cos(a)-v*step*math.sin(a);y=u*step*math.sin(a)+v*step*math.cos(a)
            if not(-9<x<w+9 and -9<y<h+9):continue
            q=1-math.hypot(x-cx,y-cy)/R
            if q>0: z=min(1,q*1.75)**.6*step*.74;d.ellipse([(x-z)*k,(y-z)*k,(x+z)*k,(y+z)*k],fill=255)
    m=np.asarray(i.resize((w,h),Image.LANCZOS))/255.;m=m*np.clip((noise(w,h,6,seed,3)-.3)*7,0,1);return im(np.ones((h,w,1))*np.array(col),m)
def splat(w,h,cx,cy,R,seed,col):
    """dry brush disc"""
    yy,xx=np.mgrid[0:h,0:w];a=np.arctan2(yy-cy,xx-cx);d=np.hypot(xx-cx,yy-cy);e=R+(noise(w,h,60,seed,5)-.5)*90
    st=noise(w,h,4,seed+1,2)*.5+nd.gaussian_filter1d(np.random.RandomState(seed).rand(h,w),40,axis=1)*0+.5*noise(w,h,30,seed+2)
    return im(np.ones((h,w,1))*np.array(col),np.clip((e-d)/3,0,1)*np.clip((st-.24)*8,0,1))
def background(w,h,seed):
    n=noise(w,h,300,seed);c=creases(w,h,seed+1,16);r=np.random.RandomState(seed);yy,xx=np.mgrid[0:h,0:w]
    g=.10+(n-.5)*.10+c*.55+r.randn(h,w)*.018
    d=nd.gaussian_filter((r.rand(h,w)>.99975).astype(float),1.0)*4;g+=np.clip(d,0,.55)
    g+=nd.gaussian_filter((r.rand(h,w)>.9975).astype(float),.6)*.35*noise(w,h,200,seed+4)
    g*=1-.35*(np.hypot((xx-w/2)/w,(yy-h/2)/h)*1.3)**2
    return im(tone(np.clip(g,0,1),(8,7,8),(232,220,200)))
def ransom(txt,size,seed,accent=RED,maxw=None):
    """title in cut-out letters"""
    r=random.Random(seed);fs=['anton','rubik-dirt','permanent-marker','anton','special-elite','rubik-distressed'];tiles=[];last=None
    pal=[(BONE,INK),((245,240,228),INK),(INK,BONE),(BONE,INK),(accent,INK),((120,112,100),(245,240,228))];lp=None
    for k,ch in enumerate(txt):
        if ch==' ': tiles.append(None);continue
        fn=r.choice([f for f in fs if f!=last]);last=fn
        ps=[p for p in pal if p is not lp and not(p[0]==accent and sum(1 for t in tiles if t and t[1])>=max(1,len(txt)//6))];pc=r.choice(ps);lp=pc
        c=ch.upper() if ch in '+lits' else r.choice([ch.upper(),ch.upper(),ch.lower()]) if fn not in('anton',) else ch.upper()
        f=font(fn,size*{'anton':.92,'rubik-dirt':.95,'permanent-marker':.98,'special-elite':1.12,'rubik-distressed':.95}[fn])
        x0,y0,x1,y1=f.getbbox(c);px=r.randint(13,20)*size/100;H=int(size*1.22);w=int(x1-x0+2*px);t=paper(w+24,H+24,seed*97+k,pc[0]);d=ImageDraw.Draw(t)
        d.text((12+px-x0,12+(H-(y1-y0))/2-y0),c,font=f,fill=pc[1])
        if r.random()<.2:
            for yy in range(12,H+12,9):d.line([(0,yy),(w+24,yy)],fill=tuple(int(v*.86) for v in pc[0]),width=1);
            d.text((12+px-x0,12+(H-(y1-y0))/2-y0),c,font=f,fill=pc[1])
        m=Image.new('L',t.size);j=lambda:r.uniform(2,11);W2,H2=t.size
        ImageDraw.Draw(m).polygon([(j(),j()),(W2-j(),j()),(W2-j(),H2-j()),(j(),H2-j())],fill=255);t.putalpha(m)
        tiles.append((rot(t.resize((t.width*2,t.height*2),Image.LANCZOS),r.uniform(-6.5,6.5)).resize((t.width+10,t.height+10),Image.LANCZOS),pc[0]==accent,r.uniform(-.05,.05)*size))
    W=sum((int(size*.42) if t is None else t[0].width-14) for t in tiles)+40;o=Image.new('RGBA',(W,int(size*1.8)));x=12
    for t in tiles:
        if t is None:x+=int(size*.42);continue
        put(o,t[0],x+t[0].width/2,size*.9+t[2],sh=.55,off=(4,6),bl=5);x+=t[0].width-14
    if maxw and o.width>maxw:o=o.resize((int(maxw),round(o.height*maxw/o.width)),Image.LANCZOS)
    return o
def finish(d,seed,out,size):
    a=np.asarray(d.convert('RGB')).astype(float);h,w=a.shape[:2];r=np.random.RandomState(seed)
    a+=nd.gaussian_filter(r.randn(h,w),.6)[...,None]*17
    f=np.zeros((h,w));q=random.Random(seed)                     # fold + scratches over everything
    for _ in range(16):
        x,y=q.uniform(0,w),q.uniform(0,h);an=q.uniform(-.5,.5)+math.pi/2;L=q.uniform(40,260)
        for t in range(int(L)):
            X,Y=int(x+math.cos(an)*t+math.sin(t/40)*3),int(y+math.sin(an)*t)
            if 0<=X<w and 0<=Y<h and q.random()>.25:f[Y,X]=1
    a+=nd.gaussian_filter(f,.7)[...,None]*90
    yy,xx=np.mgrid[0:h,0:w];a*=(1-.28*np.clip(np.hypot((xx-w/2)/w,(yy-h/2)/h)*1.5-.35,0,1))[...,None]
    Image.fromarray(np.clip(a,0,255).astype('uint8')).resize(size,Image.LANCZOS).filter(ImageFilter.UnsharpMask(1.1,60,2)).save(out,quality=88,optimize=True)
def mini(txt,seed,size=27,col=BONE):return rough_text(txt,font('special-elite',size),col,seed,eat=.3)


def title(d,lines,x,y,size,seed,maxw=780):
    """left-aligned cut-out title; y is the middle of the first line"""
    for k,t in enumerate(lines):
        t=ransom(t,size,seed+k*11,maxw=maxw);b=t.getbbox();t=t.crop(b);put(d,t,x+t.width/2+(k%2)*10,y+k*size*1.36,0)
def base(H,seed,cx,cy,R):
    d=background(1920,H,seed);d.alpha_composite(halftone(1920,H,cx+60,cy-20,R*1.75,(74,68,60),17,seed));d.alpha_composite(splat(1920,H,cx,cy,R,seed+1,RED));return d
def home(v):
    seed=5+v*7;d=base(1080,seed,1275,520,400)
    put(d,rot(sheet(news(620,560,3+v),11+v,rough=16,pad=30),-11),1690,250)
    put(d,rot(film(1120,1+v,5),9),1765,700,.7)
    put(d,rot(cut('vinyl',600,seed=2,con=1.5,mid=.42),20+v*50),895,965,.8)
    if v==0:put(d,sticker(cut('plato',1010,seed=8,con=1.8,mid=.54),11),1270,585,.7,off=(16,20),bl=16)
    if v==1:put(d,sticker(cut('platoSide',1010,seed=8,con=1.8,mid=.54),11),1255,585,.7,off=(16,20),bl=16)
    if v==2:put(d,sticker(cut('athena',1040,seed=8,con=1.9,mid=.56),11),1300,590,.7,off=(16,20),bl=16)
    put(d,rot(sticker(cut(['cassette','cassette2','cassette'][v],285,seed=5,con=1.5,mid=.42),7),[-13,10,-9][v]),1640,915,.75)
    put(d,rot(tape(190,52,4),32),1530,110,.3)
    title(d,['mogger','music'],128,430,112,[12,31,47][v])
    put(d,rot(label('For your voice chat',9+v,31),-2.5),345,745,.5)
    d.alpha_composite(wave(360,96,3+v,BONE+(235,)),(136,232))
    put(d,scribble('star',56,BONE,3+v,6),730,250,0);put(d,scribble('star',34,RED,5+v,6),812,330,0);put(d,scribble('star',40,BONE,9,5),150,905,0)
    put(d,scribble('zig',105,RED,2,8),330,850,0);put(d,rot(mini(['Side A / 3:14 am','Side B / 1:07 am','No skips / All night'][v],4),0),360,925,0)
    finish(d,seed,f'out/home{v}.jpg',(1280,720))
NOTE={'commands':'Say it, i play it','first setup':'4 steps / 1 minute','my playlists':'Your tapes','play music':'Name it. Hear it.','controls':'Hands on the mix','player':'Every button','sound':'Bass / Slowed / 8D','queue + charts':'Who is next?','playlists':'Record. Rewind. Repeat.','group settings':'Your gc, your rules','bot owner':'Backstage only'}
def page(t):
    k=list(NOTE).index(t);seed=40+k*3;H=900;cx,cy=1370,450;d=base(H,seed,cx,cy,330)
    A=lambda n,h,x=cx,y=cy,r=0,px=9,**q:put(d,rot(sticker(cut(n,h,seed=seed,**{'con':1.6,'mid':.42,**q}),px),r),x,y,.7,off=(14,18),bl=14)
    B=dict(con=1.8,mid=.54)
    if k%3!=1:put(d,rot(sheet(news(520,460,seed),seed,rough=15,pad=28),-9 if k%2 else 8),1690,190)
    if k%3!=2:put(d,rot(film(960,k,4),8 if k%2 else -7),1800 if k!=7 else 1840,560,.6)
    if t=='commands':A('mic',1150,1360,600,-9);A('cassette3',220,1640,730,12,6)
    if t=='first setup':A('athena',960,1330,500,0,10,**B);[put(d,rot(label(f' {i} ',seed+i,52,'anton'),[-8,6,-5,9][i-1]),[1010,1130,1660,1720][i-1],[250,690,300,640][i-1],.6) for i in(1,2,3,4)]
    if t=='my playlists':A('cassette2',330,1500,240,12);A('cassette3',340,1250,430,-9);A('cassette',350,1450,660,6)
    if t=='play music':A('turntable',760,1370,450,3)
    if t=='controls':A('mixer',630,1440,455,-3)
    if t=='player':A('boombox',800,1370,440,-3)
    if t=='sound':A('headphones',720,1370,430,-5,10,con=1.5,mid=.3)
    if t=='queue + charts':
        for i,(x,y) in enumerate([(1640,330),(1450,440),(1240,560)]):A('vinyl',560-i*10,x,y,i*37-20,5)
        [put(d,rot(label(f' {3-i} ',seed+i,56,'anton'),[7,-6,9][i]),[1760,1560,1080][i],[600,740,300][i],.6) for i in range(3)]
    if t=='playlists':A('cassette',360,1290,300,-11);A('cassette2',370,1480,600,8)
    if t=='group settings':A('speaker',780,1590,470,4);A('platoSide',860,1250,520,0,10,**B)
    if t=='bot owner':A('platoHP',1000,1350,540,0,10,**B);put(d,rot(label('  V I P  ',seed,56,'anton'),-12),1680,660,.6)
    put(d,rot(tape(170,48,seed),[-30,24][k%2]),[1560,1480][k%2],[90,80][k%2],.3)
    w=t.split(' ');lines=[t] if len(t)<9 else ([' '.join(w[:-1]),w[-1]] if len(w)>1 else [t])
    if t=='queue + charts':lines=['queue +','charts']
    y=430 if len(lines)==1 else 370;title(d,lines,128,y,108,seed+[0,0,2,0,0,0,0,0,0,0,0][k])
    ly=y+(len(lines)-1)*147+142;p=rot(label(NOTE[t],seed,29),[-2,2][k%2]);put(d,p,122+p.width/2,ly,.5)
    put(d,mini('Mogger Music',seed,28),250,y-140,0);put(d,scribble('star',30,RED,seed,6),410,y-142,0)
    put(d,scribble('star',50,BONE,seed+1,6),830,170,0);put(d,scribble(['zig','x','arrow'][k%3],[95,34,60][k%3],RED,seed,8),720,ly+40,0)
    finish(d,seed,'out/'+t.replace(' + ','-').replace(' ','-')+'.jpg',(1280,600))
def lambda_(x): home(int(x)) if x.isdigit() else page(x)
if __name__=='__main__':
    import os;os.makedirs('out',exist_ok=True)
    from multiprocessing import Pool
    a=sys.argv[1:] or ['0','1','2']+list(NOTE)
    with Pool(4) as p:p.map(lambda_,a)
