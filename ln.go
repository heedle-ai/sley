package sley

import "math"

// ln is the natural logarithm of x, for a finite x of at least 1, which
// is all Rank asks of it.
//
// It is here because math.Log doesn't give the same answer on every
// platform, and Rank must. The math package says so itself ("does not
// guarantee bit-identical results across architectures"), and for Log it
// is true today: on amd64 Log is assembly that rounds after every
// operation, while on arm64 it is Go code that the compiler builds with
// fused multiply-adds, which round once where two operations round
// twice. Of the 50,015,000 numbers Rank can take the logarithm of, the two
// differ in the last bit for 601,947: about one in 83.
//
// This is the same computation as math.Log's, operation for operation,
// with every product wrapped in float64() so that no compiler may fuse it
// (the Go specification: "an explicit floating-point type conversion
// rounds to the precision of the target type, preventing fusion"). What
// is left is additions, subtractions, multiplications and divisions of
// float64, each rounded as IEEE 754 says, which are the same everywhere.
// Its answers are bit for bit those of math.Log on amd64.
//
// The method and the constants are those of FreeBSD's
// /usr/src/lib/msun/src/e_log.c, by way of Go's math/log.go and
// math/log_amd64.s, and came with these notices:
//
//	====================================================
//	Copyright (C) 1993 by Sun Microsystems, Inc. All rights reserved.
//
//	Developed at SunPro, a Sun Microsystems, Inc. business.
//	Permission to use, copy, modify, and distribute this
//	software is freely granted, provided that this notice
//	is preserved.
//	====================================================
//
//	Copyright 2009 The Go Authors.
//
//	Redistribution and use in source and binary forms, with or without
//	modification, are permitted provided that the following conditions are
//	met:
//
//	   * Redistributions of source code must retain the above copyright
//	notice, this list of conditions and the following disclaimer.
//	   * Redistributions in binary form must reproduce the above
//	copyright notice, this list of conditions and the following disclaimer
//	in the documentation and/or other materials provided with the
//	distribution.
//	   * Neither the name of Google LLC nor the names of its
//	contributors may be used to endorse or promote products derived from
//	this software without specific prior written permission.
//
//	THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
//	"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
//	LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
//	A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
//	OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
//	SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
//	LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
//	DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
//	THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
//	(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
//	OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
func ln(x float64) float64 {
	const (
		ln2Hi = 6.93147180369123816490e-01 // 0x3fe62e42fee00000
		ln2Lo = 1.90821492927058770002e-10 // 0x3dea39ef35793c76
		l1    = 6.666666666666735130e-01   // 0x3FE5555555555593
		l2    = 3.999999999940941908e-01   // 0x3FD999999997FA04
		l3    = 2.857142874366239149e-01   // 0x3FD2492494229359
		l4    = 2.222219843214978396e-01   // 0x3FCC71C51D8E78AF
		l5    = 1.818357216161805012e-01   // 0x3FC7466496CB03DE
		l6    = 1.531383769920937332e-01   // 0x3FC39A09D078C69F
		l7    = 1.479819860511658591e-01   // 0x3FC2F112DF3E5244

		mantissa = 1<<52 - 1
		half     = 1022 << 52 // the sign and exponent of numbers from 0.5 up to 1
	)
	// x = f1 * 2**k, with f1 from 0.5 up to 1. Then, as the assembly does,
	// move f1 to above sqrt(2)/2, up to sqrt(2), so that f is small.
	bits := math.Float64bits(x)
	k := float64(int(bits>>52&0x7ff) - 1022)
	f1 := math.Float64frombits(bits&mantissa | half)
	if f1 <= math.Sqrt2/2 {
		f1 *= 2
		k--
	}
	f := f1 - 1

	// log(1+f) = 2s + s*R, where s = f/(2+f) and R is a polynomial in s*s.
	s := f / (2 + f)
	s2 := float64(s * s)
	s4 := float64(s2 * s2)
	t1 := float64(s2 * (l1 + float64(s4*(l3+float64(s4*(l5+float64(s4*l7)))))))
	t2 := float64(s4 * (l2 + float64(s4*(l4+float64(s4*l6)))))
	r := t1 + t2
	hfsq := float64(float64(0.5*f) * f)
	return float64(k*ln2Hi) - ((hfsq - (float64(s*(hfsq+r)) + float64(k*ln2Lo))) - f)
}
