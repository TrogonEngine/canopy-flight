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
            let bands=cos(66.0*(t-0.042*x+0.01*u));
            let mark=smoothstep(0.42,0.84,bands)*(1.0-smoothstep(0.09,0.18,width.y));
            base=mix(base,vec3<f32>(0.52,0.61,0.57),0.24*mark*smoothstep(0.23,0.59,t));
        }
        if v.part==4.0 {
            let white_tip=smoothstep(0.65,0.69,t-0.07*x);
            base=mix(base,vec3<f32>(0.92,0.89,0.79),white_tip);
        }
        base*=0.78+0.23*smoothstep(0.08,0.84,t)-0.22*edge+0.14*barbs*detail;
        base+=vec3<f32>(0.045,0.049,0.04)*shaft*fine;
        if dot(raw,eye)<0.0 && v.part==2.0 {
            base=mix(base,vec3<f32>(0.082,0.103,0.14),0.65-0.25*t);
        }
        sheen=0.16+0.08*detail*barbs;
        if v.part==7.0 {
            base*=0.75+0.26*smoothstep(0.26,0.97,t)-0.15*edge;
        }
        transmission=0.22+0.45*edge;
    } else if v.part==10.0 {
        let feather=cos(88.0*(t-0.21*abs(u)));
        base*=0.95+0.08*feather*(1.0-smoothstep(0.02,0.08,width.y));
        sheen=0.046;
    } else if v.part==6.0 {
        let highlight=textureSampleLevel(env_specular,clamp_sampler,reflect(-eye,n),0,0.0).rgb;
        return vec4<f32>(base*light.x+highlight*0.095*vis.x,1.0);
    } else if v.part==5.0 {
        sheen=0.56;
    } else {
        if v.part==8.0 || v.part==9.0 {
            let contour=t+0.095*(1.0+u)+0.002*sin(51.0*u);
            let bib=1.0-smoothstep(-0.216,-0.2,contour);
            let collar=1.0-smoothstep(0.011,0.02,abs(contour+0.177));
            let belly=select(base*1.26,vec3<f32>(0.46,0.014,0.007),v.part==8.0);
            let throat=mix(belly,vec3<f32>(0.008,0.021,0.034),bib);
            base=mix(base,mix(throat,vec3<f32>(0.85,0.78,0.61),collar),1.0-smoothstep(-0.02,0.21,u));
        }
        let q=v.local*vec3<f32>(176.0,154.0,95.0);
        base*=1.0+0.14*fine*sin(q.x+sin(q.y))*cos(q.z+q.y);
    }
    // Angle-dependent emerald to blue shift on the green mantle.
    let green=smoothstep(0.025,0.13,base.g-max(base.r,0.64*base.b));
    let grazing=1.0-clamp(dot(n,eye),0.0,1.0);
    base=mix(base,vec3<f32>(base.r,0.89*base.g,base.b+0.18*base.g),green*grazing);
    let c=plumage_light(base,n,eye,fibre,light,sheen+0.11*green,transmission);
    return vec4<f32>(c,1.0);
}
