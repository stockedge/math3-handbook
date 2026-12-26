---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:kolm-descriptions
1. $11$ はバイナリでは $1011$ なので、$\mathrm{str}(10) = 011$ になります。 $\mathrm{num}(110) = 1110_2 - 1 = 13$。コードは$\hat{s} = 111 \, 0 \, 110$です。
2. $0 \, 100 \, 1$ では、コード $100$ は $s = 0$ と $\mathrm{num}(s) = 1$ を与えるため、$D$ は $1$ を 1 回出力します。 $0 \, 10$ では、コードは $s$ の 1 ビットを通知し、プログラムが最初に終了するため、$D$ には出力がありません。
3. 空のプログラム上で固定文字列 $x$ を $C(x) > 0$ とともに出力するマシン $M$ には、$C_M(x) = 0 < C(x)$ があります。
:::

::: answer chk:kolm-incompressible
1. 最大で $2^{15} - 1 = 32767$、$15$ 未満の長さの記述の数。
2. 各 $n$ について、一部の文字列には $C(x) \ge n$ が含まれます。
3. $k = \mathrm{num}(s)$ コピーを持つプログラム $0 \, \hat{s} \, u$ の長さは $2 + 2 \lfloor \log_2(k + 1) \rfloor + n/k$ です。これは、$k = 2$ の場合は $4 + n/2$、$k \ge 3$ の場合は少なくとも $6 + n/k$、$k \ge 7$ の場合は少なくとも $8 + n/k$ です。各 $n \le 9$ および $n$ の各約数 $k$ について、これは少なくとも $n$ です。
:::

::: answer chk:kolm-uncomputable
1. $B$ が合計であるという主張では、未定義の $g(x)$ は検索を永久に停止します。
2. はい。最大で $31$ 文字列には $C(x) < 5$ が含まれるため、有限テーブルがそれを計算します。有界なので矛盾はありません。
3. どちらでもない。その補数は c.e です。 by @prop:kolm-from-above だから、それが c.e だったら。それは決定可能です(@thm:cenum-complement)。それが決定可能である場合、それは無限の c.e. になります。 @exr:kolm-immune に対する非圧縮文字列のセット。
:::

::: answer chk:kolm-chaitin
1. 最初の段落では、$T$ は $\mathsf{Q}$ が証明するものを証明します。
2. そうかもしれません。定理は $L < L_T$ については何も述べていません。
3. 証明は、$M_T$ が $\mathrm{str}(L_T)$ 上で永久に実行されることを示しています。これを見つけるための定理はありません。
:::

::: answer chk:kolm-prefix
1. はい。合計は$\frac{1}{2} + \frac{1}{4} + \frac{1}{8} + \frac{1}{8} = 1$です。
2. すべての $p$ が $M_e(p) = p$ の場合、$U$ は $\hat{e} \, 0$ と $\hat{e} \, 00$ で停止します。
3. パート 1 には $r = a < \Omega_M$ が必要です。 $\Omega_M = a$ の場合、ステージは永遠に $a$ 以下に留まる可能性があります。
:::

::: answer chk:kolm-uses
1. 次に、すべての $n$ には約 $2k \log_2 \log_2 n$ ビットの記述があり、$\mathrm{str}(n)$ よりもはるかに短くなります。
2. 次に、カットは $0$ のブロックに該当するため、貼り付けられた単語は $x \, 0^{2n} \, y^R$ になります。これは、$y \ne x$ の場合は回文ではありません。
3. いいえ、$\pi$ の桁は `compress/flate` を破りますが、$C$ は小さくなります。
:::

## 演習

::: solution exr:kolm-zeros
マシン $M(p) = 0^{\mathrm{num}(p)}$ は $\mathrm{str}(n)$ に $0^n$ を印刷するため、$C_M(0^n) = \lfloor \log_2(n + 1) \rfloor$ になります。 @thm:kolm-invarianceを適用します。 `DescribeD` は、プログラム $0 \, 1110001 \, 00$ を使用すると、$C_D(0^{16}) = 10$ を生成します。つまり、$00$ の 8 つのコピーです。
:::

::: solution exr:kolm-count-short
長さ $k$ の $2^k$ 文字列があるため、$1 + 2 + \dots + 2^{n - 1} = 2^n - 1$ の長さは $n$ 未満であり、$2^{n + 1} - 1$ の長さは最大 $n$ です。
:::

::: solution exr:kolm-go-program
```go file=examples/F5/kolm/pattern/main.go region=program
package main

import (
    "fmt"
    "strings"
)

func main() { fmt.Print(strings.Repeat("01", 4096)) }
```

このファイルには、`compress/flate` の $C_D = 28$ および $8 \cdot 14 = 112$ ビットに対して、$98$ バイト、または $784$ ビットがあります。 Go ツールチェーン、$D$、およびデコンプレッサーはマシンであるため、@thm:kolm-invariance は、独自の定数を使用して、各長さを $C$ の境界に変換します。
:::

::: solution exr:kolm-reverse
@prop:kolm-upper のパート 2 を $f(x) = x^R$ に適用します。 $(x^R)^R = x$ 以降、同じ境界が他の方向にも当てはまります。
:::

::: solution exr:kolm-double
@prop:kolm-upper のパート 2 を $f(x) = xx$ に適用します。
:::

::: solution exr:kolm-half
$n \ge 1$ の場合、@thm:kolm-incompressible の $c = 1$ を取得します。少なくとも $2^n - 2^{n - 1} + 1 = 2^{n - 1} + 1$ 文字列には $C(x) \ge n - 1$ があります。 $n = 0$ の場合、1 つの文字列 $\varepsilon$ が適格です。
:::

::: solution exr:kolm-not-monotone
$x$ を長さ $m$ および $y = 0^{m + 1}$ の非圧縮性とします。次に、$C(y) \le \log_2(m + 2) + c$ by @exr:kolm-zeros、これは、大きい $m$ の $m \le C(x)$ よりも小さくなります。
:::

::: solution exr:kolm-prefix-code
リーダーは、見つけられる場所で終了する $\widehat{\ell}$ をデコードし、$\ell$ ビットを読み取ります。 $d(n)$ が $d(n')$ のプレフィックスである場合、コードにはプレフィックスがないため、2 つのコードの長さは一致します (つまり、$\ell = \ell'$ と $\mathrm{str}(n) = \mathrm{str}(n')$)。長さは$\ell \le \log_2(n + 1)$で$2 \lfloor \log_2(\ell + 1) \rfloor + 1 + \ell$となります。
:::

::: solution exr:kolm-pair
$M$ で $\widehat{m}$ を読み取り、次に $m$ で $p$ ビットを読み取り、残りを $q$ として取得します。 $U(p) \, U(q)$と印刷されます。 $x$ と $y$ の短い記述を $p$ と $q$ にすると、プログラムの長さは $C(x) + C(y) + 2 \lfloor \log_2(C(x) + 1) \rfloor + 1$ になります。 @thm:kolm-invarianceを適用します。
:::

::: solution exr:kolm-k-upper
$M$ が $\widehat{\ell}$ を読み取り、次に $\ell$ ビット $u$ を読み取り、$u$ を出力し、他の文字列には出力しません。 @exr:kolm-prefix-code では、そのドメインにはプレフィックスがなく、$K_M(x) = |x| + 2 \lfloor \log_2(|x| + 1) \rfloor + 1$ になります。 $K$ の不変性を @sec:kolm-prefix に適用します。
:::

::: solution exr:kolm-immune
$A$ が無限の c.e. であると仮定します。非圧縮文字列のセット。 $p$ の $B$ で $L = \mathrm{num}(p)$ を設定し、$A$ をリストし、最初のメンバー $x$ を $|x| > L$ で出力します。次に、$B$ が合計であり、$L < |x| \le C(x) \le \log_2(L + 1) + c_B$ ですが、大きい $L$ では失敗します。セット$\{ x : C(x) < |x| \}$はc.e.です。 @prop:kolm-from-above によって、その補数は @thm:kolm-incompressible によって無限になります。
:::

::: solution exr:kolm-partial
$g$ がそのドメイン上で制限されていないとします。 $p$ の $B$ で $L = \mathrm{num}(p)$ を設定し、ダブテール (@alg:halt-dovetail) によってすべての文字列で $g$ を実行し、$g(x) > L$ で見つかった最初の $x$ を出力します。すると、$B$は合計となり、@thm:kolm-uncomputableの証明は矛盾を生じます。
:::

::: solution exr:kolm-kraft-converse
$c_i = \sum_{j < i} 2^{-\ell_j}$ と $p_i$ を $c_i$ の最初の $\ell_i$ 2 進数とします。 @prop:grd-kraft と同様、$p_i$ が別のプレフィックスになることはありません。合計が有限であるため、$\ell_i$ には制限がありません。したがって、$p$ 上の $M$ は、$\ell_i > |p|$ まで $p_0, p_1, \dots$ を計算し、$p = p_i$ の場合は $\mathrm{str}(i)$ を出力し、それ以外の場合は永久に実行されます。
:::

::: solution exr:kolm-omega-degree
$K \le_T A$: @sec:kolm-prefix の $g$、$V$ が $\widehat{g(e)}$ で停止したときの $e \in K$、そして @thm:kolm-omega-halting のパート 3 は、$\Omega$ の最初の $|\widehat{g(e)}|$ ビットからこれを決定します。 $A \le_T K$: $\Omega$ は非合理的であり、$\Omega_{V, s}$ は $\Omega$ に増加するため、$\Omega_{V, s}$ の最初の $i$ ビットは、すべての大きな $s$ の $\Omega$ のビットと等しくなります。したがって、$A$ は極限計算可能であり、$A \le_T \emptyset' \equiv_T K$ は @thm:ahier-limit と @prop:ahier-empty-jump によって計算可能です。
:::

::: solution exr:kolm-kolmogorov1965
組み合わせ: 有限集合 $A$ の要素は、$\log_2 |A|$ ビットを保持します。確率論的: 確率変数のシャノンのエントロピー。アルゴリズム: 最適なメソッドのための、オブジェクトの最短プログラムの長さ。コルモゴロフ氏は 3 番目の方法を好みます。これは、1 つのオブジェクトを測定し、確率分布を必要としないためです。
:::

::: solution exr:kolm-chaitin1974
Chaitin は、定理を列挙したプログラムのサイズによって形式システムを測定します。サイズ $n$ のシステムは、$L < n + c$ に対してのみ「$C(x) > L$」を証明し、$c$ はシステムから独立しています。テキストでは、$M_T$ のインデックス $e$ に対して、$L_T$ は $c_T = |\hat{e}|$ を約 $\log_2 c_T$ 上回っています。
:::

::: solution exr:kolm-compute
1. パターンのペア $(C_D, 8 \cdot \text{flate})$、$\pi$、およびフリップは、$n = 64$ の場合は $(14, 72)$、$(65, 120)$、$(65, 112)$、$n = 8192$ の場合は $(28, 112)$、$(8193, 8272)$、$(8193, 8272)$ です。 $D$ は毎回勝ちます。そのリテラルには 1 ビット余分にコストがかかりますが、`compress/flate` はヘッダーを追加します。
2. すべてのカウントはその境界を下回っています。 `Count(n, 0)` は、@chk:kolm-incompressible による $n \le 9$ の場合はゼロです。
3. $\Omega_{H, s}$ は、最初に $s = 3$ で $3/4$ に到達し、$s = 7$ で $7/8$ に到達します。
:::

::: solution exr:kolm-lean
```lean
example (n : ℕ) : ∑ k ∈ Finset.range n, 2 ^ k < 2 ^ n := by
  rw [Nat.geomSum_eq (le_refl 2) n]
  have h : 1 ≤ 2 ^ n := Nat.one_le_two_pow
  omega
```

`Nat.geomSum_eq` は合計を $(2^n - 1)/(2 - 1)$ に変換し、`omega` は $1 \le 2^n$ で終了します。これは、@sec:kolm-incompressible の開始時のカウントです。$n$ の長さの文字列よりも、$n$ より短いプログラムの方が少ないです。
:::
