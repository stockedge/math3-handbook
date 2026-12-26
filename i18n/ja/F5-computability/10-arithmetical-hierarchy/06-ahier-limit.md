---
title: 極限補題
---

$\Delta_2$ セットの 2 番目の記述には神託は必要ありません。プログラムは推測し、有限の頻度で考えを変更します。

::: definition def:ahier-limit-computable (計算可能な限界)
すべての $x$ に対して $f(x) = \lim_{s \to \infty} g(x, s)$ を含む計算可能な合計 $g \colon \mathbb{N}^2 \to \mathbb{N}$ がある場合、合計関数 $f \colon \mathbb{N} \to \mathbb{N}$ は **極限計算可能** です。セットのインジケーター関数が制限されている場合、そのセットは計算可能です。
:::

::: lean def:ahier-limit-computable
:::

停止集合は計算可能です。 $P_e$ が $s$ ステップ内の $e$ で停止する場合は $g(e, s) = 1$、それ以外の場合は $g(e, s) = 0$ とします。推測は最大 1 回変更され、その制限は $\chi_K(e)$ です。

::: theorem thm:ahier-limit (Limit lemma) {lean="none: the proof needs the use principle, which this library has not stated yet"}
セット $A \subseteq \mathbb{N}$ の場合、以下は同等です。

1. $A$ は $\Delta_2$ です。
2. $A \le_T \emptyset'$;
3. $A$ はリミット計算可能です。
:::

::: proof
($1 \Leftrightarrow 2$) これは、$n = 1$ 向けの @thm:ahier-post のパート 3 です。

($2 \Rightarrow 3$) @prop:ahier-empty-jump および @prop:ahier-preorder、$A \le_T K$ によって; Oracle プログラム $e$ で $\chi_A$ を Oracle $K$ で計算させます。 $K[s]$ を $d < s$ のセットとし、$P_d$ が $s$ ステップ内の $d$ で停止するようにします。これらの有限集合は和集合 $K$ で増加します。 $g(x, s)$ を、$x$ 上のプログラム $e$ の出力とし、$s$ ステップ内で停止する場合はオラクル $K[s]$、それ以外の場合は $0$ とします。 $x$を修正。オラクル $K$ での実行は、いくつかの $t$ ステップで停止し、いくつかの $u$ より下の数値についてのみ質問します。すべての $s \ge s_0$ には、$K[s] \cap \{ 0, \dots, u - 1 \} = K \cap \{ 0, \dots, u - 1 \}$ を備えた $s_0 \ge t$ があります。そんな$s$、@prop:ahier-useの$g(x, s) = \chi_A(x)$。

($3 \Rightarrow 1$) $\chi_A = \lim_s g(\cdot, s)$ の場合、
$$ x \in A \iff \exists s \, \forall t \ge s \; g(x, t) = 1, \qquad x \notin A \iff \exists s \, \forall t \ge s \; g(x, t) = 0 . $$
したがって、$A$ は $\Sigma_2$ および $\Pi_2$ になります。
:::

## $\Pi_2$ セットの推測

$\mathrm{Tot}$ は $\Delta_2$ (@sec:ahier-post) ではないため、収束する推測はありません。それは別の種類の推測を持っています。 $\ell(e, s)$ を最大の $n \le s$ とし、$P_e$ が各入力 $x < n$ で $s$ ステップ内で停止するようにします。 $\ell(e, s) > \ell(e, s - 1)$の場合、ステージ$s \ge 1$は拡張可能です。

::: algorithm alg:ahier-limit (全体性を推測する)
入力: プログラム $P_e$ およびステージ $s$。出力: $1$ または $0$。

1. $\ell(e, s)$ と $\ell(e, s - 1)$ を計算し、一方が時間内に停止しないまで入力 $0, 1, 2, \dots$ で $P_e$ を実行します。
2. $s \ge 1$ および $\ell(e, s) > \ell(e, s - 1)$ の場合は $1$ を出力し、それ以外の場合は $0$ を出力します。
:::

```go file=examples/F5/hier/limit.go region=guess
if s > 0 && Length(p, s) > Length(p, s-1) {
    return 1
}
return 0
```

::: proposition prop:ahier-expansionary (Expansionary stages) {lean="none: the proof is long and is left to a later pass"}
$e \in \mathrm{Tot}$ は、無限の段階で @alg:ahier-limit の推測が $1$ である場合に限ります。
:::

::: proof
$\ell(e, s)$ の長さは、$s$ では減少しません。 $P_e$ が合計で、$n$ が指定されている場合、$s \ge n$ は $n$ より下の入力の停止時間を制限します。次に、$\ell(e, s) \ge n$、つまり $\ell$ は制限がなく、無限に多くの段階で上昇します。 $P_e$ が $x_0$ で停止しない場合は、$\ell(e, s) \le x_0$ となるため、最大 $x_0$ 回上昇します。
:::

これは $\forall s \, \exists t > s \, g(e, t) = 1$ 形式の $\Pi_2$ です。 @fig:ahier-limit は 2 種類の推測を比較します。カウントダウン プログラム $P_{1298} = \mathrm{dec}(1, 3), \mathrm{dec}(0, 1)$ は、$2x + 1$ ステップ後の $x$ で停止するため、奇数段階では $1$ と推測されます。プログラム `Three` $= \mathrm{dec}(1, 5), \mathrm{dec}(1, 5), \mathrm{dec}(1, 5), \mathrm{dec}(0, 4)$ は、$1$、$2$、および $3$ ステップの後、$0$、$1$、および $2$ で停止し、より大きな入力でループします。

::: figure fig:ahier-limit {fig=f5-ahier-limit width=1.0}
上: $e \in K$ の推測。 $P_2$ は $1$ ステージで $1$ に切り替わり、$749$ ステージで $P_{374}$ になり、$P_{22}$ は $0$ のままになります。下: $P_{1298}$ と `Three` の全体性の推測。
:::

::: check chk:ahier-limit
1. $\overline{K}$ を推測してください。どのくらいの頻度で変更できますか?
2. $P_{22} = \mathrm{dec}(0, 1)$の$\ell(22, s)$とは何ですか?
3. @thm:ahier-limit の証明が $s_0 \ge t$ を選択するのはなぜですか?
:::
