#include "frame.wgsl"
#include "lit_pass.wgsl"
#include "material.wgsl"
#include "mesh.wgsl"
#include "screen_shadows.wgsl"
#include "foliage.wgsl"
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
 let world=world_position(v);
 p.clip=frame.view_proj*world;
 p.world=world.xyz;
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
 let light=-frame.sun_dir.xyz;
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
 if v.kind>5.5 {
   // Vertical rock strata and vegetation use a stable route-space projection.
   let raw=vec2<f32>(v.world.x,v.world.z-v.time);
   let q=vec2<f32>(0.86*raw.x+0.51*raw.y,0.86*raw.y-0.51*raw.x);
   let shelf=noise(q*0.016+v.world.y*0.008);
   let fissure=noise(q*0.085+vec2<f32>(v.world.y*0.014,shelf*3.6));
   let grit=noise(q*0.36+v.world.y*0.07);
   let fracture=noise(q*vec2<f32>(0.32,0.048)+vec2<f32>(shelf*2.1+fissure,v.world.y*0.06));
   let cliff=smoothstep(0.31,0.69,1.0-n.y+0.19*fissure+0.11*shelf);
   let trees=mix(vec3<f32>(0.012,0.054,0.042),vec3<f32>(0.105,0.238,0.065),shelf);
   let granite=mix(vec3<f32>(0.093,0.085,0.084),vec3<f32>(0.55,0.48,0.39),fracture);
   let strata=0.85+0.15*sin(v.world.y*0.6+q.x*0.084+2.9*fissure);
   let surface=mix(trees,granite*strata,cliff)*(0.48+grit*0.83+fissure*0.27);
   let skyfill=vec3<f32>(0.30,0.44,0.61)*v.tint.r;
   let bounced=vec3<f32>(0.58,0.43,0.22)*max(0.0,dot(n,vec3<f32>(0.91,0.36,0.18)));
   let key=vec3<f32>(2.62,1.93,1.16)*max(0.0,dot(n,light));
   let lit=surface*(skyfill+key+bounced)*mix(0.4,1.0,screen_shadows(v.clip.xy).x);
   let air=mix(vec3<f32>(0.058,0.185,0.255),haze,smoothstep(610.0,2350.0,d));
   return vec4<f32>(mix(lit,air,1.0-exp(-0.00047*d)),1.0);
 }
 if v.kind>4.5 {return vec4<f32>(v.tint*3.1,1.0);}
 let vis=canopy_visibility(v.world,n,v.clip.xy);
 let ao=mix(0.23,1.0,vis.x);
 let direct=vis.y;
 let facing=max(0.0,dot(n,light));
 let rim=pow(1.0-abs(clamp(dot(n,dir),-1.0,1.0)),3.0);
 var c=v.tint*(ao*(vec3<f32>(0.08,0.20,0.29)+vec3<f32>(0.28,0.27,0.21)*max(n.y,0.0))+vec3<f32>(1.83,1.50,0.62)*facing*direct);
 if v.kind<0.5{
#ifdef ALPHA_MASK
    let shade=vec3<f32>(0.18,0.32,0.44)+vec3<f32>(0.26,0.30,0.25)*max(n.y,0.0);
    let glow=foliage_light(n,-dir,vec2<f32>(ao,direct),shade,vec3<f32>(1.66,1.28,0.53));
    let rimlight=vec3<f32>(0.92,0.61,0.18)*rim*sun*direct;
    c=v.tint*sample.rgb*(glow+rimlight+vec3<f32>(0.40,0.27,0.08)*direct*facing);
#else
    if v.kind < -0.5 {
       let coord=vec2<f32>(v.uv.x*27.0,v.uv.y*17.0);
       let grain=noise(coord*0.45);
       let ridges=noise(coord*vec2<f32>(3.6,1.4)+grain*2.7);
       let moss=smoothstep(0.49,0.87,grain+0.19*ridges);
       let wood=mix(v.tint,vec3<f32>(0.053,0.133,0.032),moss);
       let fill=vec3<f32>(0.31,0.38,0.48)*ao+vec3<f32>(1.30,0.99,0.62)*(0.14+facing)*direct;
       c=wood*fill*(0.48+0.91*ridges);
    }
    c+=vec3<f32>(0.001,0.008,0.012);
    if v.kind>=0.0 {
    c+=vec3<f32>(0.16,0.114,0.019)*direct*facing*max(n.y,0.0);
    c+=v.tint*vec3<f32>(1.2,0.79,0.19)*rim*sun*direct;
    }
#endif
 }else if v.kind<1.5{
    let wrap=max(0.0,0.42+0.58*n.y);
    c=v.tint*((vec3<f32>(0.22,0.23,0.31)+vec3<f32>(0.58,0.65,0.67)*wrap)*ao+vec3<f32>(1.04,0.88,0.66)*direct*facing);
    if v.time<0.999 && d<14.0 {
        let barb=sin(98.0*(v.time-0.14*abs(v.uv.y)));
        let vein=1.0-smoothstep(0.018,0.065,abs(v.uv.y));
        c*=0.85+0.13*barb+0.24*vein;
        c+=v.tint.g*vec3<f32>(0.02,0.13,0.26)*pow(wrap,3.0);
    }
    c+=vec3<f32>(0.08,0.15,0.14)*rim+0.062*pow(max(0.0,dot(reflect(dir,n),light)),13.0);
 }else if v.kind<2.5 {
    let q=vec2<f32>(v.world.x,v.world.z-v.time)+vec2<f32>(0.27,-0.64)*v.world.y;
    let clusters=noise(q*0.42)+0.56*noise(q*1.13)+0.27*noise(q*3.1);
    let branches=0.15+1.53*smoothstep(0.46,1.42,clusters);
    let indirect=vec3<f32>(0.19,0.35,0.47)+max(0.0,n.y)*vec3<f32>(0.37,0.45,0.31);
    c=v.tint*(indirect*ao+vec3<f32>(1.67,1.32,0.75)*direct*facing)*(0.19+branches*0.84);
 }else if v.kind>3.5{
    let ground=vec2<f32>(v.world.x,v.world.z-v.time);
    let patch=noise(ground*0.87)+0.43*noise(ground*6.5);
    if v.tint.r>0.38 {
        let sand=mix(vec3<f32>(0.13,0.084,0.044),vec3<f32>(0.91,0.68,0.42),smoothstep(0.04,0.68,v.world.y));
        let scrub=vec3<f32>(0.018,0.097,0.047)*(0.36+patch);
        c=mix(sand*(0.44+0.46*patch+0.043*sin(ground.x*6.0+patch*4.0)),scrub,smoothstep(0.81,1.64,v.world.y+0.16*patch));
        c*=vec3<f32>(0.24,0.35,0.49)*ao+vec3<f32>(0.86,0.72,0.51)*direct;
    } else {
        c*=0.47+0.68*patch;
    }
 }

 let low=mix(vec3<f32>(0.021,0.102,0.136),haze,clamp(0.21+0.79*dir.y,0.0,1.0));
 let mist=mix(low,haze,smoothstep(145.0,1600.0,d));
 let depth=1.0-exp(-max(0.0,d-52.0)*0.0033);
 c=mix(c,mist,depth);
 let shaft=dir.x-0.68*dir.y;
 let beams=smoothstep(0.23,0.97,0.44+0.28*sin(shaft*37.0)+0.25*sin(shaft*77.0));
 c+=vec3<f32>(0.12,0.076,0.032)*direct*pow(sun,11.0)*smoothstep(4.0,50.0,d);
 c+=vec3<f32>(0.09,0.064,0.026)*beams*direct*pow(sun,4.0)*smoothstep(3.2,22.0,d)*(1.0-smoothstep(58.0,132.0,d));
 return vec4<f32>(c,1.0);
}
