---
title: 中国の剰余定理
---

女性は卵が入ったかごを持っています。一度に3つずつ取り出すと2つが残ります。一度に5つずつ取り出すと、3つが残ります。卵は何個までありますか？ 5 を法として 3 を剰余とする数値 (3、8、13、18 など) を試してください。 3 を法とした剰余は 0、2、1、0 などになります。したがって、8 個の卵が機能し、$8 + 15 = 23$、$38$、およびそれぞれの番号 $\equiv 8 \pmod{15}$ も機能します。 2 つの条件を合わせると、15 を法とする 1 つのことが正確にわかります。

## 一度に 2 つの合同式

::: theorem thm:chinese-remainder (中国の剰余定理)
$m, n \geq 1$ と $\gcd(m, n) = 1$ を整数とし、$a$ と $b$ を整数とします。次に、整数 $x$ があります。
$$ x \equiv a \pmod{m} \quad \text{and} \quad x \equiv b \pmod{n} . $$
$x'$ が別の整数の場合は、$x' \equiv x \pmod{mn}$ になります。したがって、$0 \leq x < mn$ を使用した解 $x$ は 1 つだけです。
:::

::: proof
ベズーの恒等式 (@thm:bezout) により、整数 $u$ および $v$ と $um + vn = 1$ が存在します。次に$vn = 1 - um \equiv 1 \pmod{m}$と$vn \equiv 0 \pmod{n}$。 $um \equiv 0 \pmod{m}$と$um \equiv 1 \pmod{n}$も同様です。させて
$$ x = a \cdot vn + b \cdot um . $$
$m$ をモジュロすると $a \cdot 1 + b \cdot 0 = a$、$n$ をモジュロすると $a \cdot 0 + b \cdot 1 = b$ になります。

一意性を高めるために、$x'$ を 2 番目のソリューションとします。次に$m \mid x' - x$と$n \mid x' - x$。 $\gcd(m, n) = 1$以降、$mn \mid x' - x$(@cor:div-coprime-product)も。
:::

::: lean thm:chinese-remainder
:::

これは **中国の剰余定理** です。その名前は、3 世紀から 5 世紀にかけて書かれた中国の『孫子』にある、この種の知られている中で最も古い問題に由来しています。卵の場合は、$m = 3$ と $n = 5$、$2 \cdot 3 + (-1) \cdot 5 = 1$、つまり $u = 2$ と $v = -1$ です。証明は与える
$$ x = 2 \cdot (-1) \cdot 5 + 3 \cdot 2 \cdot 3 = -10 + 18 = 8 . $$
@fig:crt-grid は、$m = 3$ および $n = 5$ の全体像を示します。 0 から 14 までの各数値を、3 を法とする剰余の行と 5 を法とする剰余の列に入力します。各セルには、定理が示すとおり、正確に 1 つの数値が入ります。

::: figure fig:crt-grid {fig=f1-crt-grid width=0.55}
グリッド内の 0 ～ 14 の数値を、3 (行) を法とする剰余と 5 (列) を法とする剰余で表します。 $x$ から $x + 1$ に移動すると、1 行下、1 列右に移動し、端で折り返されます。ウォークでは 15 個のセルのそれぞれを 1 回ずつ訪問します。色の付いたセルには 8、卵の問題の答えが入ります。
:::

証明もアルゴリズムです。拡張 Euclid アルゴリズムを実行して $u$ と $v$ を見つけ、$x$ を計算します。囲碁では:

```go file=examples/F1/crt/crt.go region=crt
// Solve returns the x with 0 <= x < m*n, x = a mod m and x = b mod n. The
// moduli must be coprime, with m, n >= 1; ok is false when gcd(m, n) != 1.
// With u*m + v*n = 1 from the extended algorithm, the number v*n is 1 mod m
// and 0 mod n, and u*m is 0 mod m and 1 mod n. So a*v*n + b*u*m works.
func Solve(a, m, b, n int64) (x int64, ok bool) {
    g, u, v := extendedGCD(m, n)
    if g != 1 {
        return 0, false
    }
    x = mod(a*v, m)*n + mod(b*u, n)*m
    return x % (m * n), true
}
```

この定理は、その数に関する帰納法によって、3 つ以上の合同式に拡張されます。

::: corollary cor:pc-crt-many (いくつかの合同式)
$n_1, \dots, n_k \geq 1$ がペアごとに素であるとします。これは、$i \neq j$ の $\gcd(n_i, n_j) = 1$ を意味します。次に、任意の整数 $a_1, \dots, a_k$ に対して、合同式 $x \equiv a_i \pmod{n_i}$ は共通の解を持ち、それは $n_1 n_2 \cdots n_k$ を法とする一意です。
:::

::: proof
$k$ の誘導により。ケース$k = 1$はクリアです。 $k \geq 2$ の場合、帰納法仮説により、最初の $k - 1$ 合同式、一意のモジュロ $N = n_1 \cdots n_{k-1}$ の解 $y$ が得られます。したがって、$x$ は、$x \equiv y \pmod{N}$ および $x \equiv a_k \pmod{n_k}$ のときに、すべての $k$ の合同式を正確に解決します。 $N$ の各素因数は、$n_i$ の一部を $i < k$ で除算するため、$n_k$ を除算しません。したがって、$\gcd(N, n_k) = 1$、および @thm:chinese-remainder は、一意のモジュロ $N n_k$ の解を与えます。
:::

::: example ex:pc-sunzi (孫子の問題)
孫子は、3 で割ると余り 2、5 で割ると余り 3、7 で割ると余り 2 となる数を求めます。最初の 2 つの条件は、卵と同様に、$x \equiv 8 \pmod{15}$ を与えます。次に、$8, 23, 38, \dots$ モジュロ 7: $8 \equiv 1$ および $23 \equiv 2$ を試してください。つまり、$x \equiv 23 \pmod{105}$、そして23が孫子の出した答えです。
:::

## 再びオイラーのファイ関数

定理により、$\varphi$ の計算が簡単になります。 @fig:crt-grid では、数値 $x$ は、3 と 5 が互いに素であるとき、正確に 15 と互いに素です。つまり、その行が行 0 ではなく、その列が列 0 ではないときです。そのようなセルは $2 \cdot 4 = 8$ 個あるため、$\varphi(15) = 8 = \varphi(3) \varphi(5)$ になります。

::: proposition prop:pc-phi-multiplicative (製品のファイ)
$\gcd(m, n) = 1$の場合は$\varphi(mn) = \varphi(m) \varphi(n)$。
:::

::: proof
各 $x$ と $0 \leq x < mn$ を $(x \bmod m, x \bmod n)$ のペアに送信します。 @thm:chinese-remainder により、これは $(r, s)$ と $0 \leq r < m$ および $0 \leq s < n$ のペアへの全射です。数値 $x$ は、$m$ および $n$ と互いに素である場合に限り、$mn$ と互いに素です。これは、素数が $m$ または $n$ (@thm:euclid-lemma) を除算するときに正確に $mn$ を除算するためです。 $\gcd(x, m) = \gcd(x \bmod m, m)$(@lem:gcd-step)も。したがって、全単射は、$x$ の共素を $mn$ に、$r$ と $m$ の共素および $s$ と $n$ の共素のペアに正確に送信します。 $\varphi(m) \varphi(n)$ のようなペアがあります。
:::

素数 $p^k$ の場合、$p^k$ と互いに素でない 1 から $p^k$ までの数は $p$ の倍数であり、それらは $p^{k-1}$ 個あります。つまり$\varphi(p^k) = p^k - p^{k-1}$。この命題を使用すると、$n$ の因数分解から $\varphi(n)$ を計算できます。たとえば、$\varphi(100) = \varphi(4) \varphi(25) = 2 \cdot 20 = 40$。 2 つの異なる素数 $p$ と $q$ の場合、
$$ \varphi(pq) = (p - 1)(q - 1) . $$
このケースは次のセクションの基礎となります。

::: pitfall pit:pc-crt-coprime
定理には互いに素な係数が必要です。合同式 $x \equiv 1 \pmod{4}$ と $x \equiv 2 \pmod{6}$ には共通の解がありません。1 つ目は $x$ を奇数にし、2 つ目は $x$ を偶数にします。互いに素でない係数に対する解が存在する場合、その解は積の法ではなく lcm の法のみで一意になります。また、$\varphi(mn) = \varphi(m) \varphi(n)$ は条件がなければ失敗します: $\varphi(4) = 2$ ではなく、$\varphi(2) \varphi(2) = 1$。
:::

::: check chk:pc-crt
1. $x \equiv 1 \pmod{4}$ と $x \equiv 2 \pmod{5}$ を解きます。
2. 2、3、4、5、6 で割ったときに余り 1 が残り、7 の倍数となる最小の正の $x$ を見つけます。
3. 2 番目の方法で $\varphi(100)$ を計算します。1 から 100 までの、2 でも 5 でも割り切れない数値を数えます。
:::
