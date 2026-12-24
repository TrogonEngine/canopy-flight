#include "frame.wgsl"
#include "lit_pass.wgsl"
#include "material.wgsl"
#include "mesh.wgsl"
#include "coverage.wgsl"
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
#ifdef LEAF_RELIEF
 @location(7) tangent: vec3<f32>,
#endif
};

@vertex fn vs_main(v:VSIn)->Out{
 var p:Out;
 let world=world_position(v);
 p.clip=frame.view_proj*world;
 p.world=world.xyz;
 p.normal=surface_normal(model_of(v),v.normal).xyz;
 p.tint=v.tangent.xyz*v.color.rgb;
 p.kind=select(v.uv.x,3.0,v.tangent.w==3.0);
 p.time=v.color.w;
 p.uv=v.uv;
 p.fade=v.fade;
#ifdef ALPHA_MASK
 p.kind=select(0.0,2.0,v.tangent.w>1.5);
#endif
#ifdef LEAF_RELIEF
 p.kind=0.0;
 p.tint=v.color.rgb*v.tangent.w;
 p.tangent=(model_of(v)*vec4<f32>(v.tangent.xyz,0.0)).xyz;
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
@fragment fn fs_main(v:Out)->
#ifdef TROGON_SAMPLE_COVERAGE
 CoveredColor {
#else
 @location(0) vec4<f32>{
#endif
#ifdef ALPHA_MASK
 let sample=textureSample(base_color_tex,material_sampler,v.uv);
 let cutout=cutout_coverage(sample.a,material.alpha.x);
 if cutout==0u {discard;}
 let mask=cutout & cell_coverage(v.clip.xy,v.fade);
#else
 let mask=cell_coverage(v.clip.xy,v.fade);
#endif
 if mask==0u {discard;}
 let delta=v.world-frame.camera_pos.xyz;
 let d=length(delta);
 let dir=normalize(delta);
 let geometric=normalize(v.normal);
 var n=geometric;
#ifdef LEAF_RELIEF
 n=foliage_detail_normal(geometric,v.tangent,sample.rg,0.94*(1.0-smoothstep(16.0,48.0,d)));
#endif
 let light=-frame.sun_dir.xyz;
 let sun=max(0.0,dot(dir,light));
 // Constants below describe white daylight. Follow the hour of the packet,
 // with the blue cast of moonlight.
 let sky=frame.env.x*mix(vec3<f32>(1.0),vec3<f32>(0.62,0.80,1.22),frame.horizon.w);
 let wet=frame.climate.x;
#ifndef ALPHA_MASK
 if v.kind>5.5 {
   // Vertical rock strata and vegetation use a stable route-space projection.
   let raw=vec2<f32>(v.world.x,v.world.z-v.time);
   let q=vec2<f32>(0.86*raw.x+0.51*raw.y,0.86*raw.y-0.51*raw.x);
   // Project the strata onto both vertical axes. A top-down projection
   // alone smears the rock texture on steep slopes.
   let shelf=noise(q*0.025+v.world.y*0.012);
   let warp=noise(q*0.094+shelf*1.72);
   let face=vec2<f32>(raw.x,v.world.y+raw.x*0.19);
   let side=vec2<f32>(raw.y,v.world.y-raw.y*0.32);
   let weight=n.x*n.x/max(0.001,dot(n.xz,n.xz));
   let freq=vec2<f32>(0.26,0.114);
   let cracks=mix(noise(face*freq+warp),noise(side*freq+warp),weight);
   let vein=1.0-smoothstep(0.0,0.13,abs(cracks-0.47));
   let grain=noise(q*0.73+vec2<f32>(0.31,-0.48)*v.world.y);
   let fissure=0.45*cracks+0.33*warp+0.22*grain;
   let cliff=smoothstep(0.36,0.62,1.0-n.y+0.24*fissure+0.10*shelf);
   let trees=mix(vec3<f32>(0.006,0.032,0.026),vec3<f32>(0.078,0.193,0.063),shelf);
   let granite=mix(vec3<f32>(0.043,0.044,0.049),vec3<f32>(0.39,0.34,0.29),smoothstep(0.21,0.82,fissure));
   let strata=0.88+0.12*sin(v.world.y*1.41+q.x*0.23+4.6*warp)-0.39*vein;
   let surface=mix(trees,granite*strata,cliff)*(0.4+grain*0.77+warp*0.48);
   let skyfill=vec3<f32>(0.30,0.44,0.61)*v.tint.r*sky;
   let bounced=vec3<f32>(0.58,0.43,0.22)*frame.sun_color.rgb*max(0.0,dot(n,vec3<f32>(0.91,0.36,0.18)));
   let key=vec3<f32>(2.62,1.93,1.16)*max(0.0,dot(n,light))*cloud_visibility(v.world)*frame.sun_color.rgb;
   let lit=surface*(skyfill+key+bounced)*mix(0.4,1.0,screen_shadows(v.clip.xy).x);
   return covered_color(lit,mask);
 }
 if v.kind>4.5 {return covered_color(v.tint*3.1,mask);}
#endif
 let vis=canopy_visibility(v.world,geometric,v.clip.xy);
 let ao=mix(0.23,1.0,vis.x);
 let direct=vis.y;
 let beam=frame.sun_color.rgb*direct;
 let facing=max(0.0,dot(n,light));
 let rim=pow(1.0-abs(clamp(dot(n,dir),-1.0,1.0)),3.0);
 var c=v.tint*(ao*sky*(vec3<f32>(0.08,0.20,0.29)+vec3<f32>(0.28,0.27,0.21)*max(n.y,0.0))+vec3<f32>(1.83,1.50,0.62)*facing*beam);
 if v.kind<0.5{
#ifdef ALPHA_MASK
    let shade=sky*(vec3<f32>(0.18,0.32,0.44)+vec3<f32>(0.26,0.30,0.25)*max(n.y,0.0));
    let glow=foliage_light(n,-dir,vec2<f32>(ao,direct),shade,vec3<f32>(1.66,1.28,0.53));
    let rimlight=vec3<f32>(0.92,0.61,0.18)*rim*sun*beam;
    var pigment=sample.rgb;
#ifdef LEAF_RELIEF
    pigment=vec3<f32>(1.04,0.96,0.67)*sample.b*sample.b;
#endif
    c=v.tint*pigment*(glow+rimlight+vec3<f32>(0.40,0.27,0.08)*beam*facing);
    c=c*(1.0-0.24*wet)+(1.0+2.2*wet)*foliage_sheen(n,-dir,vec2<f32>(ao*frame.env.x,direct))*(1.0-smoothstep(20.0,64.0,d));
#else
    if v.kind < -0.5 {
       let coord=vec2<f32>(v.uv.x*8.0,v.uv.y*49.0);
       let grain=noise(coord*0.45);
       let ridges=noise(coord*vec2<f32>(3.6,1.4)+grain*2.7);
       let moss=smoothstep(0.62,0.95,grain+0.15*ridges);
       let wood=mix(v.tint,vec3<f32>(0.064,0.094,0.037),moss);
       let fill=vec3<f32>(0.31,0.38,0.48)*ao*sky+vec3<f32>(1.30,0.99,0.62)*(0.14+facing)*beam;
       c=wood*fill*(0.58+0.72*ridges);
       if v.kind < -2.5 {
           // Scars from fallen fronds wrap around the bowed stem.
           let band=fract(51.0*v.uv.y+0.17*grain+0.07*sin(6.283185*v.uv.x));
           let scar=smoothstep(0.60,0.89,band)*(1.0-smoothstep(0.90,1.0,band));
           let shaft=smoothstep(0.92,1.04,v.uv.y);
           let bark=mix(v.tint,vec3<f32>(0.14,0.195,0.046),shaft);
           c=fill*bark*(0.66+0.59*grain+0.19*ridges-0.4*scar*(1.0-smoothstep(25.0,70.0,d)));
       }
    }
    c+=vec3<f32>(0.001,0.008,0.012)*sky;
    if v.kind>=0.0 {
    c+=vec3<f32>(0.16,0.114,0.019)*beam*facing*max(n.y,0.0);
    c+=v.tint*vec3<f32>(1.2,0.79,0.19)*rim*sun*beam;
    }
#endif
 }else if v.kind<2.5 {
#ifdef ALPHA_MASK
    let indirect=vec3<f32>(0.28,0.45,0.57)*ao*sky;
    let key=vec3<f32>(1.90,1.55,0.72)*beam*(0.16+facing);
    c=v.tint*sample.rgb*(indirect+key);
#endif
#ifndef ALPHA_MASK
 }else if v.kind<3.5{
    let visibility=vec2<f32>(ao,direct);
    let shade=sky*mix(vec3<f32>(0.095,0.14,0.15),vec3<f32>(0.39,0.49,0.51),0.5+0.5*n.y);
    let lit=foliage_light(n,-dir,visibility,shade,vec3<f32>(1.39,1.10,0.44));
    let rib=1.0-smoothstep(0.02,0.05,abs(v.uv.x-0.5));
    let pigment=mix(v.tint,vec3<f32>(0.22,0.14,0.037),rib*0.52);
    c=pigment*lit+foliage_sheen(n,-dir,vec2<f32>(ao*frame.env.x,direct))*(0.75+1.6*wet);
 }else if v.kind>3.5{
    let ground=vec2<f32>(v.world.x,v.world.z-v.time);
    let soilPatch=noise(ground*0.87)+0.43*noise(ground*6.5);
    if v.tint.r>0.38 {
        let sand=mix(vec3<f32>(0.13,0.084,0.044),vec3<f32>(0.91,0.68,0.42),smoothstep(0.04,0.68,v.world.y));
        let scrub=vec3<f32>(0.018,0.097,0.047)*(0.36+soilPatch);
        c=mix(sand*(0.44+0.46*soilPatch+0.043*sin(ground.x*6.0+soilPatch*4.0)),scrub,smoothstep(0.81,1.64,v.world.y+0.16*soilPatch));
        c*=vec3<f32>(0.24,0.35,0.49)*ao*sky+vec3<f32>(0.86,0.72,0.51)*beam;
    } else {
        c*=0.47+0.68*soilPatch;
    }
#endif
 }

 return covered_color(c,mask);
}
