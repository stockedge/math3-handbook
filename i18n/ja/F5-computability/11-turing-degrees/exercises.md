---
title: 演習
---

::: exercise exr:tdeg-antisymmetric {level=1}
$\le_m$ はセット上で反対称ですか: $A \le_m B$ と $B \le_m A$ は $A = B$ を暗示しますか?
:::

::: exercise exr:tdeg-k-join {level=1}
$K \oplus K \equiv_m K$ と $K \oplus \overline{K}$ がどちらでもないことを示します。共同研究者でもありません。
:::

::: exercise exr:tdeg-finite-simple {level=1}
有限集合は単純ですか?無限の補数を持つ決定可能な集合は単純ですか?
:::

::: exercise exr:tdeg-zero-degree {level=1}
$\emptyset$、$\mathbb{N}$、および偶数は、m 次が異なりますが、すべて $\mathbf{0}$ 内にあることを示します。
:::

::: exercise exr:tdeg-m-not-one {level=2}
$\{ 0 \} \equiv_m \{ 0, 1 \}$ を表示しますが、$\{ 0, 1 \} \le_1 \{ 0 \}$ は表示しません。したがって、$1$ 度はいくつかの m 度に分割されます。
:::

::: exercise exr:tdeg-diagonal-creative {level=2}
$\{ e : \varphi_e(e) = 0 \}$ がクリエイティブであることを示してください。
:::

::: exercise exr:tdeg-productive {level=2}
@prop:tdeg-k-creative を使用して、$\overline{K}$、$E = \{ e : W_e = \emptyset \}$、および $\mathrm{Tot}$ が生産的であることを示します。
:::

::: exercise exr:tdeg-join-lub {level=2}
$\deg(A \oplus B)$ がチューリング度の $\deg(A)$ と $\deg(B)$ の最小上限であることを示します。
:::

::: exercise exr:tdeg-simple-intersection {level=2}
$S_1$ と $S_2$ を単純にしてみましょう。 $S_1 \cap S_2$ が単純であることを示します。
:::

::: exercise exr:tdeg-above-uncountable {level=2}
各度 $\mathbf{a}$ の上には数え切れないほど多くの度があることを示してください。
:::

::: exercise exr:tdeg-injury-bound {level=3}
@alg:tdeg-friedberg-muchnik では、要件 $R_i$ が最大 $2^i$ 回作用することを示します。
:::

::: exercise exr:tdeg-independent {level=3}
ビルドは、すべての $i \ne j$ に対して $A_0, A_1, A_2, \dots \le_T \emptyset'$ と $A_i \not\le_T A_j$ を設定します。各セットに 1 つの文字列を持つ有限拡張子を使用します。
:::

::: exercise exr:tdeg-relative {level=3}
各セット $C$ に、$C \le_T A$、$C \le_T B$、$A, B \le_T C'$、$A \not\le_T B$、$B \not\le_T A$ を含むセット $A, B$ があることを示します。
:::

::: exercise exr:tdeg-effective-inseparable {level=3}
$A = \{ e : \varphi_e(e) = 0 \}$ と $B = \{ e : \varphi_e(e) = 1 \}$ とします。 $A \subseteq W_a$、$B \subseteq W_b$、$W_a \cap W_b = \emptyset$ の場合は常に $q(a, b) \notin W_a \cup W_b$ となるような合計計算可能な $q$ を見つけます。再び@thm:cenum-inseparableを推測します。
:::

::: exercise exr:tdeg-post1944 {level=4 source=post1944}
ポストのアドレスを読んでください。彼はC.Eを呼び出します。すべてが $\overline{S}$ を満たす、ペアごとに素な有限集合 $D_0, D_1, \dots$ の計算可能なシーケンスがない場合は、無限補数 *hypersimple* で $S$ を設定します。ここで、$n$ を入力としたプログラムは、$D_n$ のリストを出力します。超単純集合が単純であることを示します。 Post が除外した $K$ の超単純セットへの縮小はどれですか?
:::

::: exercise exr:tdeg-friedberg1957 {level=4 source=friedberg1957}
フリードバーグのメモを読んでください。彼の構築を @alg:tdeg-friedberg-muchnik と比較してください。彼はどのようにして証人を選び、どのように計算を保護しているのでしょうか?
:::

::: exercise exr:tdeg-compute {level=2 compute=true}
Go パッケージ `examples/F5/priority` を使用します。

1. `FriedbergMuchnik(First(50), 300)` を実行します。アクションを数えて最後のアクションを見つけ、要件が損なわれていないことを確認します。その理由を説明してください。
2. `First(49)` の前に `Wait` を指定して再度実行します。どの要件が影響を受けるのか、またその頻度はどれくらいですか?
:::

::: exercise exr:tdeg-lean {level=2 lean=true}
Lean with Mathlib で、`partrec_iff_forall_turingReducible` を使用して、2 つの部分再帰関数 $f, g \colon \mathbb{N} \rightharpoonup \mathbb{N}$ がチューリングに相当する `f ≡ᵀ g` であることを証明します。これは部分再帰関数の `TuringDegree` について何を示しているのでしょうか?
:::

::: lean exr:tdeg-lean
:::
