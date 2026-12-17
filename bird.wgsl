#include "frame.wgsl"
#include "lit_pass.wgsl"
#include "material.wgsl"
#include "mesh.wgsl"
#include "screen_shadows.wgsl"
#include "foliage.wgsl"
#include "plumage.wgsl"

struct BirdOut {
    @builtin(position) @invariant clip: vec4<f32>,
    @location(0) world: vec3<f32>,
    @location(1) normal: vec3<f32>,
    @location(2) tint: vec3<f32>,
    @location(3) @interpolate(flat) part: f32,
    @location(4) uv: vec2<f32>,
    @location(5) local: vec3<f32>,
};

@vertex fn vs_main(v:VSIn)->BirdOut {
    var p:BirdOut;
    let world=world_position(v);
    p.clip=frame.view_proj*world;
    p.world=world.xyz;
    p.normal=(model_of(v)*vec4<f32>(v.normal,0.0)).xyz;
    p.part=v.uv.x;
    p.uv=vec2<f32>(v.uv.y,v.tangent.w);
    p.local=v.pos;
    // Beaks, eyes and markings keep their own colours in a tinted flock.
    p.tint=v.tangent.xyz*select(v.color.rgb,vec3<f32>(1.0),p.part==5.0 || p.part==6.0);
    if p.part==2.0 || p.part==3.0 || p.part==4.0 {
        // Preserve dark flight feathers on colourful birds.
        p.tint=v.tangent.xyz*mix(v.color.rgb,vec3<f32>(1.0),0.76);
    }
    return p;
}

@fragment fn fs_main(v:BirdOut)->@location(0) vec4<f32> {
    let to_eye=frame.camera_pos.xyz-v.world;
    let eye=normalize(to_eye);
    let raw=normalize(v.normal);
    let face=select(-raw,raw,dot(raw,eye)>0.0);
    let n=normalize(face+eye*max(0.0,0.12-dot(face,eye)));
    let vis=canopy_visibility(v.world,n,v.clip.xy);
    let light=vec2<f32>(0.31+0.69*vis.x,vis.y);
    var base=v.tint;
    let u=v.uv.x;
    let t=v.uv.y;
    let width=fwidth(v.uv);
    let tangent=dpdx(v.world)*dpdy(u)-dpdy(v.world)*dpdx(u);
    let axis=tangent-n*dot(n,tangent);
    let fibre=axis*inverseSqrt(max(dot(axis,axis),1e-16));
    let fine=1.0-smoothstep(5.0,18.0,length(to_eye));
    let footprint=fwidth(v.local);
    let strand_filter=1.0-smoothstep(0.0035,0.014,max(footprint.x,max(footprint.y,footprint.z)));
    var sheen=0.16;
    var transmission=0.0;
    if v.part==2.0 || v.part==3.0 || v.part==4.0 || v.part==7.0 {
        // Filter markings in feather coordinates before they fall below a pixel.
        let x=abs(u);
        let barbs=cos(147.0*(t-0.18*x+0.024*u));
        let detail=1.0-smoothstep(0.012,0.055,width.y+0.18*width.x);
        let shaft=(1.0-smoothstep(0.015,0.045+width.x,x))*min(1.0,0.048/max(width.x,0.001));
        let edge=smoothstep(0.70,1.0,x);
        if v.part==3.0 {
            let bands=cos(84.0*(t-0.061*x+0.017*u)+0.53*sin(17.0*u+33.0*t));
            let mark=smoothstep(0.18,0.88,bands)*(1.0-smoothstep(0.03,0.075,width.y));
            base=mix(base,vec3<f32>(0.47,0.46,0.42),(0.03+0.18*mark)*smoothstep(0.18,0.62,t));
        }
        if v.part==4.0 {
            let white_tip=smoothstep(0.86,0.873,t-0.034*x);
            let stripe=smoothstep(0.08,0.6,cos(112.0*(t-0.029*x)+0.31*sin(17.0*u)));
            let fade=1.0-smoothstep(0.014,0.055,width.y);
            base=mix(base,vec3<f32>(0.48,0.45,0.39),0.36*mix(0.41,stripe,fade)*smoothstep(0.55,0.79,t));
            base=mix(base,vec3<f32>(0.53,0.51,0.45),white_tip);
        }
        let rim=smoothstep(0.81,0.96,x)*(1.0-smoothstep(0.11,0.52,width.x));
        if v.part==2.0 {
            base+=vec3<f32>(0.08,0.066,0.045)*rim*smoothstep(0.22,0.85,t);
        }
        base*=0.78+0.23*smoothstep(0.08,0.84,t)-0.22*edge+0.14*barbs*detail;
        base+=vec3<f32>(0.032,0.029,0.024)*shaft*fine;
        if dot(raw,eye)<0.0 && v.part==2.0 {
            base=mix(base,vec3<f32>(0.095,0.091,0.087),0.65-0.25*t);
        }
        sheen=0.125+0.07*detail*barbs;
        if v.part==7.0 {
            base*=0.75+0.26*smoothstep(0.26,0.97,t)-0.15*edge;
        }
        transmission=0.22+0.45*edge;
    } else if v.part==12.0 {
        let grain=cos(50.0*t-13.0*abs(u)+1.2*sin(6.0*u));
        base*=0.83+0.25*t-0.15*abs(u)+0.095*grain*strand_filter;
        sheen=0.053;
        transmission=0.2;
    } else if v.part==11.0 {
        return vec4<f32>(vec3<f32>(1.65,1.61,1.47),1.0);
    } else if v.part==10.0 || v.part==8.0 {
        // Down follows the contour of the head and breast. Bend the
        // fibres towards the nape and filter them at grazing angles.
        let flank=abs(v.local.x);
        let along=t+0.16*u;
        let across=flank*0.81+0.27*v.local.y-0.19*t;
        let tuft=sin(91.0*across+4.0*sin(30.0*along)+2.2*sin(50.0*flank));
        let grain=sin(536.0*across+2.8*tuft+3.6*sin(85.0*along));
        let barb=sin(355.0*across-42.0*along+1.9*sin(77.0*flank)+tuft);
        let fuzz=0.004*strand_filter*(grain+barb);
        let emerald=mix(vec3<f32>(0.007,0.047,0.058),vec3<f32>(0.017,0.118,0.076),smoothstep(-0.3,0.95,u));
        if v.part==10.0 {
            let mask=smoothstep(-0.055,0.027,t+0.065+0.76*v.local.y+fuzz);
            let brow=smoothstep(0.032,0.084,v.local.y+fuzz);
            let hood=mix(emerald,vec3<f32>(0.051,0.137,0.071),smoothstep(0.07,0.19,v.local.y));
            base=mix(vec3<f32>(0.005,0.009,0.015),hood,max(mask,brow));
        } else {
            let line=t+0.114*(u+1.0)+0.206+fuzz;
            let white_band=1.0-smoothstep(0.013,0.023,abs(line));
            let scarlet=mix(vec3<f32>(0.25,0.013,0.015),vec3<f32>(0.54,0.032,0.028),smoothstep(-0.9,0.1,u));
            let bib=mix(vec3<f32>(0.006,0.014,0.024),emerald,smoothstep(-0.41,-0.21,t));
            let vent=mix(bib,scarlet,smoothstep(-0.018,0.014,line));
            base=mix(mix(vent,vec3<f32>(0.79,0.76,0.65),white_band),emerald,smoothstep(-0.09,0.23,u+fuzz*2.0));
        }
        base*=1.0+0.058*tuft+fine*strand_filter*(0.12*grain+0.085*barb);
        sheen=0.042;
    } else if v.part==6.0 {
        let highlight=textureSampleLevel(env_specular,clamp_sampler,reflect(-eye,n),0,0.0).rgb;
        return vec4<f32>(base*light.x+highlight*0.036*vis.x,1.0);
    } else if v.part==5.0 {
        sheen=0.22;
    } else {
        if v.part==9.0 {
            let contour=t+0.095*(1.0+u)+0.002*sin(51.0*u);
            let bib=1.0-smoothstep(-0.216,-0.2,contour);
            let collar=1.0-smoothstep(0.011,0.02,abs(contour+0.177));
            let belly=base*1.26;
            let throat=mix(belly,vec3<f32>(0.008,0.021,0.034),bib);
            base=mix(base,mix(throat,vec3<f32>(0.85,0.78,0.61),collar),1.0-smoothstep(-0.02,0.21,u));
        }
        let q=v.local*vec3<f32>(176.0,154.0,95.0);
        base*=1.0+0.14*fine*sin(q.x+sin(q.y))*cos(q.z+q.y);
    }
    // Angle-dependent emerald to blue shift on the green mantle.
    let green=smoothstep(0.025,0.13,base.g-max(base.r,0.64*base.b));
    let grazing=1.0-clamp(dot(n,eye),0.0,1.0);
    base=mix(base,vec3<f32>(base.r,0.89*base.g,base.b+0.115*base.g),green*grazing);
    let c=plumage_light(base,n,eye,fibre,light,sheen+0.04*green,transmission);
    // Fibres scatter skylight at the silhouette, particularly against
    // backlight. Keep the effect local to the bird and attenuate it in shade.
    let facing=clamp(dot(-frame.sun_dir.xyz,-eye),0.0,1.0);
    let sky=0.25+0.75*max(n.y,0.0);
    let rim=pow(grazing,3.0)*sky*(0.21+0.79*facing);
    let fuzz_color=mix(vec3<f32>(0.34,0.41,0.52),vec3<f32>(0.39,0.67,0.58),green);
    let diffuse=base*sky*facing*0.51;
    return vec4<f32>(c+(fuzz_color*rim*0.29+diffuse)*light.x,1.0);
}
