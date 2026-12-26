---
title: 真実と階層構造
---

F2は、真の文のコードの集合$\mathrm{Tr}$が$\mathfrak{N}$(@thm:inc-tarski)で定義できないことを証明しました。階層は 2 番目の証明を与えます。

$n \ge 1$ にしましょう。 $\Sigma_n$ 文は、有界数式の前に、無制限の量化子のブロック (最初の $\exists$) が $n$ 交互に配置された文です。しましょう
$$ \mathrm{Tr}_{\Sigma_n} = \{ \ulcorner \sigma \urcorner : \sigma \text{ is a } \Sigma_n \text{ sentence and } \mathfrak{N} \models \sigma \} $$
ゲーデル番号は @def:inc-godel-number です。

::: proposition prop:ahier-truth (Truth by levels) {lean="none: the statement uses a numbering of the sentences of arithmetic, which Mathlib does not have"}
1. すべての $n \ge 1$ について、$\mathrm{Tr}_{\Sigma_n}$ は $\Sigma_n$ 完全です。
2. セットは、$\mathfrak{N}$ (@def:dfn-definable) で定義できる場合にのみ算術的になります。
3. $\mathrm{Tr}$ は算術演算ではありません。
:::

::: proof
1. $x$ が $\Sigma_n$ センテンスをコード化するかどうかは決定可能です。 $\mathrm{Sat}(\sigma, a_1, \dots, a_n)$ は、ブロック $i$ の変数が $a_i$ (@thm:rgm-sequence-coding) によってコード化されたシーケンスのエントリを受け取るときに、$\sigma$ の有界部分が true であるとします。それは@alg:pa-delta-zeroによって決定可能であり、
$$ x \in \mathrm{Tr}_{\Sigma_n} \iff x \text{ codes a } \Sigma_n \text{ sentence } \sigma \wedge \exists a_1 \, \forall a_2 \cdots \mathsf{Q} a_n \, \mathrm{Sat}(\sigma, a_1, \dots, a_n), $$
これは、@thm:ahier-closure による $\Sigma_n$ です。ここで、$B$ を $\Sigma_n$ とし、@prop:ahier-contraction のパート 2 と同様に式 $\beta(x)$ で定義します。すると、$x \in B \iff \ulcorner \beta(\bar{x}) \urcorner \in \mathrm{Tr}_{\Sigma_n}$、$x \mapsto \ulcorner \beta(\bar{x}) \urcorner$が計算可能になります。
2. @prop:ahier-contraction のパート 2 によって、$\Sigma_n$ セットが定義可能になります。逆に、定義式は、数量詞のない行列といくつかのブロック $m$ を含むプレネックス式 (@thm:fol-prenex) と論理的に同等です。 @prop:ahier-contraction のパート 2 では、$\Sigma_m$ または $\Pi_m$ セット、つまり $\Sigma_{m + 1}$ セットを定義します。
3. パート 2 では、これは @thm:inc-tarski になります。対角補題なしの証明: $\mathrm{Tr}$ が $\Sigma_n$ であると仮定します。 $\Sigma_{n + 1}$ センテンスのコードをそれ自体に送信し、他のすべての数値を $\ulcorner 0 = S(0) \urcorner$ に送信するマップは、$\mathrm{Tr}_{\Sigma_{n + 1}}$ を $\mathrm{Tr}$ に短縮します。つまり、$\mathrm{Tr}_{\Sigma_{n + 1}}$ は、@thm:ahier-closure による $\Sigma_n$ になります。パート 1 では、$\emptyset^{(n + 1)}$ も同様で、次に $\Pi_{n + 1}$ が @thm:ahier-proper と対戦します。
:::

@fig:ahier-truth はいくつかの真実の文を並べ替えます。

::: figure fig:ahier-truth {fig=f5-ahier-truth width=1.0}
@alg:ahier-classify によってレベル別にソートされた真実の文。各 $\mathrm{Tr}_{\Sigma_n}$ は算術演算です。 $\mathrm{Tr}$ セットはあらゆるレベルを満たし、どれにも当てはまりません。
:::

## 理論とレベル

すべての理論 $T \supseteq \mathsf{Q}$ は、真実の $\Sigma_1$ 文 (@thm:ginc-sigma-one-complete) を証明します。 $\Pi_1$ 文と $\Pi_2$ 文では理論が異なります。 $\mathsf{PA}$ は真の $\Pi_1$ 文 $\forall x \, (\bar{0} + x = x)$ を証明しますが、$\mathsf{Q}$ は証明しません (@exr:ginc-pi-one)。アッカーマン関数 (@def:prec-ackermann) の全体は、グラフ (@thm:ginc-ce-sigma-one) の $\Sigma_1$ 式を介して、真の $\Pi_2$ 文と同等です。このような自然な式については、$\mathsf{PA}$ は入れ子帰納法によって証明します。

::: check chk:ahier-truth
1. $\mathrm{Tr}_{\Sigma_1}$ は c.e.ですか?その補数は c.e ですか?
2. 証明のマップが単射法なのはなぜですか?
3. $\{ \ulcorner \sigma \urcorner : \sigma \text{ a true } \Pi_2 \text{ sentence} \}$ は算術ですか?
:::
