attribute vec4 grain; // Lane, phase, Gaussian offset and size
uniform vec2 viewport;
uniform vec2 origin;
uniform vec2 approved;
uniform vec2 pending;
uniform vec2 rejected;
uniform vec2 cuts;
uniform float time;
uniform float packet;
uniform float scale;
varying vec4 light;

void main() {
  vec2 end;
  vec3 color;
  float share;
  if (grain.x < cuts.x) {
    end = approved;
    color = vec3(.427, 1., .690);
    share = cuts.x;
  } else if (grain.x < cuts.y) {
    end = pending;
    color = vec3(1., .776, .361);
    share = cuts.y - cuts.x;
  } else {
    end = rejected;
    color = vec3(1., .498, .557);
    share = 1. - cuts.y;
  }
  float t = fract(grain.y + time * (.105 + .17 * grain.w));
  float s = 1. - t;
  vec2 handle = vec2(.5 * (end.x - origin.x), 0.);
  vec2 pos = s*s*s*origin + 3.*s*s*t*(origin+handle) + 3.*s*t*t*(end-handle) + t*t*t*end;
  vec2 tangent = (s*s + t*t)*handle + 2.*s*t*(end-origin-2.*handle);
  vec2 normal = normalize(vec2(-tangent.y,tangent.x));
  float width = (5. + 46. * sqrt(share)) * min(1., viewport.x/480.);
  float pinch = .075 + .925 * pow(4.*s*t, .85);
  float ripple = sin(14.*t + 5.*grain.z - time*1.6);
  pos += normal * width * pinch * (.44 * grain.z + .085 * ripple);
  float burst = 1. + 3.*exp(-pow(abs(t - packet) / .085, 2.));
  float fade = smoothstep(0.,.05,t) * smoothstep(0.,.07,s);
  float size = grain.w * grain.w;
  gl_PointSize = scale * (.85 + 1.9 * size) * burst;
  gl_Position = vec4((pos / viewport * 2. - 1.) * vec2(1., -1.), 0., 1.);
  light = vec4(color, 1.) * fade * (.23 + .77 * size) * burst;
}
