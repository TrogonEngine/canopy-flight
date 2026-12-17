#include "frame.wgsl"
#include "lit_pass.wgsl"
#include "material.wgsl"
#include "mesh.wgsl"
struct Out {
 @builtin(position) @invariant clip: vec4<f32>,
 @location(0) world: vec3<f32>,
 @location(1) normal: vec3<f32>,
 @location(2) tint: vec3<f32>,
 @location(3) kind: f32,
 @location(4) time: f32,
};

@vertex fn vs_main(v:VSIn)->Out{
 var p:Out;
 p.clip=clip_position(v);
 p.world=world_position(v).xyz;
 p.normal=(model_of(v)*vec4<f32>(v.normal,0.0)).xyz;
 p.tint=v.tangent.xyz*v.color.rgb;
 p.kind=v.uv.x;
 p.time=v.color.w;
 return p;
}
fn noise(p:vec2<f32>)->f32{
 let u=floor(p);
 let f=fract(p);
 let s=f*f*(vec2<f32>(3.0)-2.0*f);
 let k=dot(u,vec2<f32>(127.1,311.7));
 let a=fract(sin(vec4<f32>(k,k+127.1,k+311.7,k+438.8))*43758.545);
 return mix(mix(a.x,a.y,s.x),mix(a.z,a.w,s.x),s.y);
}
@fragment fn fs_main(v:Out)->@location(0) vec4<f32>{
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
    c*=0.46+0.94*sunpatch;
    c+=vec3<f32>(0.001,0.008,0.012);
    c+=vec3<f32>(0.16,0.114,0.019)*sunpatch*facing*max(n.y,0.0);
    c+=v.tint*vec3<f32>(1.2,0.79,0.19)*rim*sun;
 }else if v.kind<1.5{
    c=v.tint*(vec3<f32>(0.74,0.70,0.76)+vec3<f32>(1.04,0.88,0.66)*facing);
    c+=vec3<f32>(0.08,0.15,0.14)*rim+0.062*pow(max(0.0,dot(reflect(dir,n),light)),13.0);
 }else if v.kind<2.5{
    let p=v.world.xz;
    let ripple=noise(p*vec2<f32>(2.0,9.0)+vec2<f32>(v.time,0.1*v.time));
    c=mix(vec3<f32>(0.005,0.13,0.15),haze,0.17+ripple*0.18)+vec3<f32>(1.0,0.7,0.28)*smoothstep(0.72,0.9,ripple)*sun;
 }
 let low=mix(vec3<f32>(0.021,0.102,0.136),haze,clamp(0.21+0.79*dir.y,0.0,1.0));
 let mist=mix(low,haze,smoothstep(145.0,1600.0,d));
 let depth=1.0-exp(-max(0.0,d-8.0)*0.008);
 c=mix(c,mist,depth);
 let shaft=dir.x-0.68*dir.y;
 let beams=smoothstep(0.23,0.97,0.44+0.28*sin(shaft*37.0)+0.25*sin(shaft*77.0));
 c+=vec3<f32>(0.23,0.135,0.042)*pow(sun,11.0)*smoothstep(4.0,50.0,d);
 c+=vec3<f32>(0.09,0.064,0.026)*beams*pow(sun,4.0)*smoothstep(3.2,22.0,d)*(1.0-smoothstep(58.0,132.0,d));
 return vec4<f32>(c,1.0);
}
