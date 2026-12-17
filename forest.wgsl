#include "frame.wgsl"
#include "lit_pass.wgsl"
#include "material.wgsl"
#include "mesh.wgsl"
#include "screen_shadows.wgsl"
struct Out {
 @builtin(position) @invariant clip: vec4<f32>,
 @location(0) world: vec3<f32>,
 @location(1) normal: vec3<f32>,
 @location(2) tint: vec3<f32>,
 @location(3) kind: f32,
 @location(4) time: f32,
 @location(5) uv: vec2<f32>,
 @location(6) @interpolate(flat) fade: f32,
};

@vertex fn vs_main(v:VSIn)->Out{
 var p:Out;
 p.clip=clip_position(v);
 p.world=world_position(v).xyz;
 p.normal=(model_of(v)*vec4<f32>(v.normal,0.0)).xyz;
 p.tint=v.tangent.xyz*v.color.rgb;
 p.kind=v.uv.x;
 p.time=v.color.w;
 if v.uv.x==1.0 {p.time=v.tangent.w;}
 p.uv=v.uv;
 p.fade=v.fade;
#ifdef ALPHA_MASK
 p.kind=0.0;
#endif
 return p;
}
fn noise(p:vec2<f32>)->f32{
 let u=floor(p);
 let f=fract(p);
 let s=f*f*(vec2<f32>(3.0)-2.0*f);
 let x=vec4<f32>(u.x,u.x+1.0,u.x,u.x+1.0);
 let y=vec4<f32>(u.y,u.y,u.y+1.0,u.y+1.0);
 let a=fract(sin(x*127.1+y*311.7)*43758.545);
 return mix(mix(a.x,a.y,s.x),mix(a.z,a.w,s.x),s.y);
}
@fragment fn fs_main(v:Out)->@location(0) vec4<f32>{
#ifdef ALPHA_MASK
 let sample=textureSample(base_color_tex,material_sampler,v.uv);
 if sample.a < material.alpha.x {discard;}
#endif
 if cell_hidden(v.clip.xy,v.fade) {discard;}
 let delta=v.world-frame.camera_pos.xyz;
 let d=length(delta);
 let dir=normalize(delta);
 let n=normalize(v.normal);
 let light=normalize(vec3<f32>(0.16,0.143,-1.0));
 let sun=max(0.0,dot(dir,light));
 let haze=vec3<f32>(0.17,0.48,0.64)+vec3<f32>(0.68,0.37,0.10)*pow(sun,10.0);
 if v.kind>2.5 && v.kind<3.5 {
   let u=dir.xz/max(0.02,dir.y+0.045)*3.0;
   let cloud=noise(u)+0.52*noise(u*2.3)+0.23*noise(u*6.2);
   var c=mix(haze,vec3<f32>(0.061,0.35,0.71),smoothstep(0.0,0.58,dir.y));
   c=mix(c,vec3<f32>(1.65,1.45,1.04),smoothstep(0.84,1.31,cloud)*smoothstep(0.04,0.26,dir.y)*0.7);
   c+=vec3<f32>(2.4,1.15,0.4)*pow(sun,79.0)+vec3<f32>(6.0,4.0,2.0)*smoothstep(0.99918,0.99938,sun);
   return vec4<f32>(c,1.0);
 }
 if v.kind>4.5 {return vec4<f32>(v.tint*3.1,1.0);}
 let facing=max(0.0,dot(n,light));
 let rim=pow(1.0-abs(clamp(dot(n,dir),-1.0,1.0)),3.0);
 var c=v.tint*(vec3<f32>(0.08,0.20,0.29)+vec3<f32>(0.28,0.27,0.21)*max(n.y,0.0)+vec3<f32>(1.83,1.50,0.62)*facing);
 if v.kind<0.5{
    let beam=0.5+0.5*sin(v.world.x*0.8+v.world.y*0.21)*sin(v.world.y*0.97+v.world.x*0.47);
    let sunpatch=smoothstep(0.25,0.77,beam);
#ifdef ALPHA_MASK
    let shade=vec3<f32>(0.14,0.29,0.58)+vec3<f32>(0.18,0.19,0.10)*max(n.y,0.0);
    let glow=vec3<f32>(2.34,1.74,0.86)*(0.12+0.88*abs(dot(n,light)))*(0.42+sunpatch);
    c=v.tint*sample.rgb*(shade+glow+vec3<f32>(1.13,0.78,0.24)*rim*sun);
#else
    c*=0.46+0.94*sunpatch;
    if v.kind < -0.5 {
       let coord=vec2<f32>(v.uv.x*27.0,v.uv.y*17.0);
       let grain=noise(coord*0.45);
       let ridges=noise(coord*vec2<f32>(3.6,1.4)+grain*2.7);
       let moss=smoothstep(0.49,0.87,grain+0.19*ridges);
       let wood=mix(v.tint,vec3<f32>(0.053,0.133,0.032),moss);
       let fill=vec3<f32>(0.17,0.28,0.33)+vec3<f32>(0.79,0.64,0.34)*facing*(0.25+sunpatch);
       c=wood*fill*(0.48+0.91*ridges);
    }
    c+=vec3<f32>(0.001,0.008,0.012);
    if v.kind>=0.0 {
    c+=vec3<f32>(0.16,0.114,0.019)*sunpatch*facing*max(n.y,0.0);
    c+=v.tint*vec3<f32>(1.2,0.79,0.19)*rim*sun;
    }
#endif
 }else if v.kind<1.5{
    let wrap=max(0.0,0.42+0.58*n.y);
    c=v.tint*(vec3<f32>(0.22,0.23,0.31)+vec3<f32>(0.58,0.65,0.67)*wrap+vec3<f32>(1.04,0.88,0.66)*facing);
    if v.time<0.999 && d<14.0 {
        let barb=sin(98.0*(v.time-0.14*abs(v.uv.y)));
        let vein=1.0-smoothstep(0.018,0.065,abs(v.uv.y));
        c*=0.85+0.13*barb+0.24*vein;
        c+=v.tint.g*vec3<f32>(0.02,0.13,0.26)*pow(wrap,3.0);
    }
    c+=vec3<f32>(0.08,0.15,0.14)*rim+0.062*pow(max(0.0,dot(reflect(dir,n),light)),13.0);
 }else if v.kind>3.5{
    let ground=vec2<f32>(v.world.x,v.world.z-v.time);
    let patch=noise(ground*0.87)+0.43*noise(ground*6.5);
    if v.tint.r>0.38 {
        let sand=mix(vec3<f32>(0.13,0.084,0.044),vec3<f32>(0.91,0.68,0.42),smoothstep(0.04,0.68,v.world.y));
        let scrub=vec3<f32>(0.018,0.097,0.047)*(0.36+patch);
        c=mix(sand*(0.44+0.46*patch+0.043*sin(ground.x*6.0+patch*4.0)),scrub,smoothstep(0.81,1.64,v.world.y+0.16*patch));
    } else {
        c*=0.47+0.68*patch;
    }
 }
 let occlusion=screen_shadows(v.clip.xy).x;
 c*=mix(0.32,1.0,occlusion);
 let low=mix(vec3<f32>(0.021,0.102,0.136),haze,clamp(0.21+0.79*dir.y,0.0,1.0));
 let mist=mix(low,haze,smoothstep(145.0,1600.0,d));
 let depth=1.0-exp(-max(0.0,d-36.0)*0.004);
 c=mix(c,mist,depth);
 let shaft=dir.x-0.68*dir.y;
 let beams=smoothstep(0.23,0.97,0.44+0.28*sin(shaft*37.0)+0.25*sin(shaft*77.0));
 c+=vec3<f32>(0.23,0.135,0.042)*pow(sun,11.0)*smoothstep(4.0,50.0,d);
 c+=vec3<f32>(0.09,0.064,0.026)*beams*pow(sun,4.0)*smoothstep(3.2,22.0,d)*(1.0-smoothstep(58.0,132.0,d));
 return vec4<f32>(c,1.0);
}
