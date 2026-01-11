#![feature(portable_simd)]

use std::simd::prelude::*;

#[unsafe(no_mangle)]
pub extern "C" fn dot_product(vpa: *const f64, vpb: *const f64, len: usize) -> f64 {
    let a = unsafe { std::slice::from_raw_parts(vpa, len) };
    let b = unsafe { std::slice::from_raw_parts(vpb, len) };

    let mut sum = f64x8::splat(0.0);
    let chunks = len / 8;

    for i in 0..chunks {
        let va = f64x8::from_slice(&a[i * 8..]);
        let vb = f64x8::from_slice(&b[i * 8..]);
        sum += va * vb;
    }

    let mut final_sum = sum.reduce_sum();

    for i in (chunks * 8)..len {
        final_sum += a[i] * b[i]
    }

    final_sum
}

#[unsafe(no_mangle)]
pub extern "C" fn magnitude(vpa: *const f64, vpb: *const f64, len: usize) -> f64 {
    let a = unsafe { std::slice::from_raw_parts(vpa, len) };
    let b = unsafe { std::slice::from_raw_parts(vpb, len) };

    let mut norm_a = f64x8::splat(0.0);
    let mut norm_b = f64x8::splat(0.0);
    let chunks = len / 8;

    for i in 0..chunks {
        let av = f64x8::from_slice(&a[i * 8..]);
        norm_a += av * av;

        let bv = f64x8::from_slice(&b[i * 8..]);
        norm_b += bv * bv;
    }

    let mut final_norm_a = norm_a.reduce_sum();
    let mut final_norm_b = norm_b.reduce_sum();

    for i in (chunks * 8)..len {
        final_norm_a += a[i] * a[i];
        final_norm_b += b[i] * b[i];
    }

    final_norm_a.sqrt() * final_norm_b.sqrt()
}
