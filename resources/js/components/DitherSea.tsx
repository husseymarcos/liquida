import { useEffect, useRef } from 'react';

import seaImage from '../../images/auth-sea.png';

const VERTEX = 'attribute vec2 p; void main() { gl_Position = vec4(p, 0.0, 1.0); }';

const FRAGMENT = `
precision highp float;
uniform vec2 uSize;
uniform float uDpr;
uniform float uCell;
uniform float uTime;
uniform float uPhotoOn;
uniform float uTop;
uniform vec4 uRect;
uniform vec4 uCalm;
uniform vec4 uDrops[12];
uniform vec3 uInk;
uniform vec3 uDeep;
uniform vec3 uCyan;
uniform vec3 uFoam;
uniform sampler2D uPhoto;

float bayer2(vec2 a) { a = floor(a); return fract(a.x / 2.0 + a.y * a.y * 0.75); }
float bayer4(vec2 a) { return bayer2(0.5 * a) * 0.25 + bayer2(a); }
float bayer8(vec2 a) { return bayer4(0.5 * a) * 0.25 + bayer2(a); }

float hash(vec2 p) {
    p = fract(p * vec2(123.34, 456.21));
    p += dot(p, p + 45.32);
    return fract(p.x * p.y);
}
float noise(vec2 p) {
    vec2 i = floor(p);
    vec2 f = fract(p);
    f = f * f * (3.0 - 2.0 * f);
    return mix(mix(hash(i), hash(i + vec2(1.0, 0.0)), f.x),
               mix(hash(i + vec2(0.0, 1.0)), hash(i + vec2(1.0, 1.0)), f.x), f.y);
}
float fbm(vec2 p) {
    return noise(p) * 0.55 + noise(p * 2.1 + 7.3) * 0.28 + noise(p * 4.3 + 2.9) * 0.17;
}

void main() {
    vec2 css = vec2(gl_FragCoord.x, uSize.y * uDpr - gl_FragCoord.y) / uDpr;
    vec2 cell = floor(css / uCell);
    vec2 p = (cell + 0.5) * uCell;
    vec2 q = p;
    float lift = 0.0;
    for (int i = 0; i < 12; i++) {
        vec4 d = uDrops[i];
        float age = uTime - d.z;
        if (age < 0.0 || age > 3.5) continue;
        vec2 away = p - d.xy;
        float dist = length(away);
        float ring = dist - age * 210.0;
        float wave = exp(-pow(ring / 42.0, 2.0)) * exp(-age * 1.5) * d.w;
        q -= normalize(away + 0.001) * wave * 30.0;
        lift += wave * cos(ring * 0.11) * 0.55;
    }

    float depth = p.y / uSize.y;
    vec2 flow = vec2(q.x * 0.0052 + uTime * 0.05, q.y * 0.034 - uTime * 0.03);
    float swell = fbm(flow + fbm(flow * 0.6 + uTime * 0.04) * 1.4);
    float sea = 0.06 + pow(swell, 2.2) * 0.75 + smoothstep(0.45, 1.0, depth) * pow(swell, 3.0) * 1.5;

    vec2 uv = (q - uRect.xy) / uRect.zw;
    uv.x += sin(uv.y * 34.0 + uTime * 1.1) * 0.0022;
    uv.y += sin(uv.x * 9.0 + uTime * 0.8) * 0.004;
    float inside = step(0.0, uv.x) * step(0.0, uv.y) * step(uv.y, 1.0);
    float edge = smoothstep(0.0, 0.3, uv.x + (swell - 0.5) * 0.2)
        * smoothstep(0.0, 0.06, uv.y) * (1.0 - smoothstep(0.92, 1.0, uv.y));
    float photo = texture2D(uPhoto, clamp(uv, 0.0, 1.0)).r;
    float level = mix(sea, photo, inside * edge * uPhotoOn);

    level *= mix(uCalm.x, 1.0, smoothstep(uCalm.y, uCalm.z, uCalm.w > 0.5 ? p.x / uSize.x : 1.0 - depth));
    level += lift;

    float threshold = bayer8(cell);
    float dissolve = smoothstep(uSize.y - 170.0, uSize.y - 6.0, p.y);
    dissolve = max(dissolve, (1.0 - smoothstep(6.0, 170.0, p.y)) * uTop);
    if (threshold < dissolve) { gl_FragColor = vec4(0.0); return; }

    float v = clamp(level, 0.0, 0.999) * 3.0;
    float tone = floor(v) + step(threshold + 0.01, fract(v));
    vec3 color = tone < 0.5 ? uInk : tone < 1.5 ? uDeep : tone < 2.5 ? uCyan : uFoam;
    gl_FragColor = vec4(color, 1.0);
}`;

const TONES = { uInk: '--ds-sea-ink', uDeep: '--ds-sea-deep', uCyan: '--ds-sea-cyan', uFoam: '--ds-sea-foam' };
const PHOTO_RATIO = 1761 / 1320;

function compile(gl: WebGLRenderingContext) {
    const program = gl.createProgram();
    for (const [type, source] of [
        [gl.VERTEX_SHADER, VERTEX],
        [gl.FRAGMENT_SHADER, FRAGMENT],
    ] as const) {
        const shader = gl.createShader(type)!;
        gl.shaderSource(shader, source);
        gl.compileShader(shader);
        gl.attachShader(program, shader);
    }
    gl.linkProgram(program);
    return gl.getProgramParameter(program, gl.LINK_STATUS) ? program : null;
}

function luminance(image: HTMLImageElement) {
    const width = 264;
    const height = Math.round(width * PHOTO_RATIO);
    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext('2d')!;
    ctx.imageSmoothingQuality = 'high';
    ctx.filter = 'blur(0.9px)';
    ctx.drawImage(image, 0, 0, width, height);
    const pixels = ctx.getImageData(0, 0, width, height);
    for (let i = 0; i < pixels.data.length; i += 4) {
        const luma = (pixels.data[i] * 0.3 + pixels.data[i + 1] * 0.59 + pixels.data[i + 2] * 0.11) / 255;
        const level = Math.max(0, Math.min(1, (luma - 0.19) / 0.78));
        pixels.data[i] = (level + (level * level * (3 - 2 * level) - level) * 0.7) * 255;
    }
    return pixels;
}

interface DitherSeaProps {
    dolphin?: boolean;
    dissolveTop?: boolean;
}

export default function DitherSea({ dolphin = false, dissolveTop = false }: DitherSeaProps) {
    const ref = useRef<HTMLCanvasElement>(null);

    useEffect(() => {
        const canvas = ref.current!;
        const host = canvas.parentElement!;
        const gl = canvas.getContext('webgl', { premultipliedAlpha: true, antialias: false });
        const program = gl && compile(gl);
        if (!gl || !program) {
            canvas.style.background = 'var(--ds-sea-ink)';
            return;
        }

        gl.useProgram(program);
        gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
        gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
        const position = gl.getAttribLocation(program, 'p');
        gl.enableVertexAttribArray(position);
        gl.vertexAttribPointer(position, 2, gl.FLOAT, false, 0, 0);
        const at = (name: string) => gl.getUniformLocation(program, name);
        const uniforms = { time: at('uTime'), drops: at('uDrops'), photoOn: at('uPhotoOn') };

        const styles = getComputedStyle(canvas);
        for (const [uniform, token] of Object.entries(TONES)) {
            const hex = parseInt(styles.getPropertyValue(token).trim().slice(1), 16);
            gl.uniform3f(at(uniform), ((hex >> 16) & 255) / 255, ((hex >> 8) & 255) / 255, (hex & 255) / 255);
        }
        gl.uniform1f(at('uTop'), dissolveTop ? 1 : 0);

        const still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
        const drops = new Float32Array(48).fill(-100);
        const started = performance.now();
        const now = () => (still ? 4 : (performance.now() - started) / 1000);
        let slot = 0;
        let frame = 0;
        let visible = false;

        const draw = () => {
            gl.uniform1f(uniforms.time, now());
            gl.uniform4fv(uniforms.drops, drops);
            gl.drawArrays(gl.TRIANGLES, 0, 3);
        };
        const loop = () => {
            draw();
            frame = visible ? requestAnimationFrame(loop) : 0;
        };

        const resize = () => {
            const { width, height } = host.getBoundingClientRect();
            const dpr = Math.min(2, window.devicePixelRatio || 1);
            canvas.width = Math.round(width * dpr);
            canvas.height = Math.round(height * dpr);
            gl.viewport(0, 0, canvas.width, canvas.height);
            gl.uniform2f(at('uSize'), width, height);
            gl.uniform1f(at('uDpr'), dpr);
            const wide = width >= 900;
            gl.uniform1f(at('uCell'), wide ? 3 : 2);
            const photoWidth = wide ? Math.max(width * 0.6, height * 0.86) : width * 1.04;
            const photoHeight = photoWidth * PHOTO_RATIO;
            const x = wide ? width - photoWidth * 0.98 : width * -0.02;
            const y = wide ? height * 0.46 - photoHeight * 0.4 : 36;
            gl.uniform4f(at('uRect'), x, y, photoWidth, photoHeight);
            if (!dolphin) gl.uniform4f(at('uCalm'), 0.25, 0.2, 0.75, 1);
            else if (wide) gl.uniform4f(at('uCalm'), 0.1, 0.24, 0.56, 1);
            else gl.uniform4f(at('uCalm'), 0.1, 0.44, 0.64, 0);
            draw();
        };

        const drop = (event: PointerEvent, strength: number) => {
            const box = canvas.getBoundingClientRect();
            drops.set([event.clientX - box.left, event.clientY - box.top, now(), strength], slot * 4);
            slot = (slot + 1) % 12;
        };
        let last = { x: 0, y: 0 };
        const onMove = (event: PointerEvent) => {
            if (Math.hypot(event.clientX - last.x, event.clientY - last.y) < 80) return;
            last = { x: event.clientX, y: event.clientY };
            drop(event, 0.45);
        };
        const onDown = (event: PointerEvent) => drop(event, 1.5);

        gl.uniform1f(uniforms.photoOn, 0);
        const image = new Image();
        image.crossOrigin = 'anonymous';
        image.onload = () => {
            gl.bindTexture(gl.TEXTURE_2D, gl.createTexture());
            gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, luminance(image));
            gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
            gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
            gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
            gl.uniform1f(uniforms.photoOn, 1);
            draw();
        };
        if (dolphin) image.src = seaImage;

        const sizes = new ResizeObserver(resize);
        sizes.observe(host);
        const visibility = new IntersectionObserver(([entry]) => {
            visible = entry.isIntersecting && !still;
            if (visible && !frame) loop();
        });
        visibility.observe(canvas);
        if (!still) {
            host.addEventListener('pointermove', onMove);
            host.addEventListener('pointerdown', onDown);
        }
        return () => {
            visible = false;
            cancelAnimationFrame(frame);
            sizes.disconnect();
            visibility.disconnect();
            host.removeEventListener('pointermove', onMove);
            host.removeEventListener('pointerdown', onDown);
        };
    }, [dolphin, dissolveTop]);

    return <canvas ref={ref} aria-hidden="true" className="pointer-events-none absolute inset-0 h-full w-full" />;
}
