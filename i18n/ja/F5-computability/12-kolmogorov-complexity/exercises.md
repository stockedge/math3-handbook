---
title: 演習
---

::: exercise exr:kolm-zeros {level=1}
定数 $c$ とすべての $n$ について $C(0^n) \le \log_2(n + 1) + c$ を示します。 $C_D(0^{16})$を計算します。
:::

::: exercise exr:kolm-count-short {level=1}
$n$ 未満の長さの文字列はいくつありますか?長さが最大 ​​$n$ のものはいくつありますか?
:::

::: exercise exr:kolm-go-program {level=1}
$(01)^{4096}$ (長さ $8192$ のパターン) を出力する短い Go プログラムを作成します。ビット単位の長さを $C_D$ および `compress/flate` の @sec:kolm-uses からの境界と比較します。 $C$ の 3 つの上限がすべて定数に達しているのはなぜですか?
:::

::: exercise exr:kolm-reverse {level=1}
$C(x^R) \le C(x) + c$ を表示します。ここで、$x^R$ は $x$ を反転したものです。 $|C(x^R) - C(x)| \le c$ であると推測します。
:::

::: exercise exr:kolm-double {level=2}
定数 $c$ とすべての $x$ について $C(xx) \le C(x) + c$ を示します。
:::

::: exercise exr:kolm-half {level=2}
長さ $n$ の文字列の半分以上が $C(x) \ge n - 1$ を満たすことを示します。
:::

::: exercise exr:kolm-not-monotone {level=2}
$C$ は長さとともに増加しないことを示します。文字列 $x, y$ と $|x| < |y|$ および $C(x) > C(y)$ があります。
:::

::: exercise exr:kolm-prefix-code {level=2}
番号 $n$ の場合、$d(n) = \widehat{\ell} \, \mathrm{str}(n)$ とします。ここで、$\ell = |\mathrm{str}(n)|$ および $\widehat{\ell}$ は、$\mathrm{str}(\ell)$ のコードです。これらの文字列がプレフィックスのないセットを形成し、$|d(n)| \le \log_2(n + 1) + 2 \log_2(\log_2(n + 1) + 1) + 1$ であることを示します。
:::

::: exercise exr:kolm-pair {level=2}
$C(xy) \le C(x) + C(y) + 2 \log_2(C(x) + 1) + c$ を表示します。
:::

::: exercise exr:kolm-k-upper {level=2}
$K(x) \le |x| + 2 \log_2(|x| + 1) + c$ を表示します。
:::

::: exercise exr:kolm-immune {level=3}
無限の ce がないことを示してください。文字列のセットは非圧縮文字列で構成されます。 $\{ x : C(x) < |x| \}$ は単純であると推測します (@def:tdeg-simple)。
:::

::: exercise exr:kolm-partial {level=3}
$g$ を、$g(x)$ が定義されている場合はどこでも、文字列から $\mathbb{N}$ と $g(x) \le C(x)$ までの部分計算可能な関数とします。 $g$ がそのドメインに制限されていることを示します。
:::

::: exercise exr:kolm-kraft-converse {level=3}
$\ell_0 \le \ell_1 \le \cdots$ を、$\sum_i 2^{-\ell_i} \le 1$ で計算可能な正の整数のシーケンスとします。すべての $i$ に対して、$K_M(\mathrm{str}(i)) \le \ell_i$ を使用してプレフィックスのないマシン $M$ を構築します。 @prop:grd-kraftの構造を使用します。
:::

::: exercise exr:kolm-omega-degree {level=3}
$A = \{ i : \omega_i = 1 \}$ を $\Omega$ のビット $1$ の位置のセットとする。 $A \equiv_T K$ (@def:ahier-turing-reducible) を表示します。
:::

::: exercise exr:kolm-kolmogorov1965 {level=4 source=kolmogorov1965}
コルモゴロフの論文を読んでください。彼は、情報量を定義する 3 つの方法、組み合わせ、確率、アルゴリズムを比較しています。それぞれについて説明し、なぜ 3 番目を好むのかを説明してください。
:::

::: exercise exr:kolm-chaitin1974 {level=4 source=chaitin1974}
Chaitin の論文を読んでください。彼は正式なシステムで情報をどのように測定し、@thm:kolm-chaitin のどの形式を証明するのでしょうか?この境界をテキストの定数 $L_T$ と比較します。
:::

::: exercise exr:kolm-compute {level=2 compute=true}
Go パッケージ `examples/F5/kolm` を使用します。

1. $n = 64$ および $n = 8192$ の場合は、`Pattern(n)`、`PiBits(n)`、および `Flips(n)` で `Upper` を実行します。どの文字列に対してどの境界が適しているのか、またその理由は何ですか?
2. $n \le 16$ および $c \le 4$ に対して `Count(n, c)` を実行し、バインドされた $2^{n - c} - 1$ に対して各カウントを確認します。 $n$ が `Count(n, 0)` ゼロになるのはどれですか?またその理由は何ですか?
3. `OmegaStages(1024)` を実行します。 $\Omega_{H, s}$ が最初に $3/4$ および $7/8$ に到達するのはどの段階ですか?
:::

::: exercise exr:kolm-lean {level=2 lean=true}
Lean with Mathlib で、`Nat.geomSum_eq` を使用して、すべての自然数 `n` に対して `∑ k ∈ Finset.range n, 2 ^ k < 2 ^ n` を証明します。これは @thm:kolm-incompressible のどのステップをチェックしますか?
:::

::: lean exr:kolm-lean
:::
