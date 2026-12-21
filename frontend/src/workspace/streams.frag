precision mediump float;
varying vec4 light;
void main() {
  vec2 delta = gl_PointCoord * 2. - 1.;
  float falloff = max(0., 1. - dot(delta, delta));
  gl_FragColor = light * falloff * falloff;
}
