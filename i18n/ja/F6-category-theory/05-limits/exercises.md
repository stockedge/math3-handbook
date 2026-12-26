---
title: 演習
---

::: exercise exr:lim-grp-terminal {level=1}
自明なグループが $\mathsf{Grp}$ の初期オブジェクトと終端オブジェクトの両方であることを示します。 $\mathsf{Ring}$ の初期オブジェクトと終端オブジェクトを見つけて、それらが同型ではないことを示します。
:::

::: exercise exr:lim-poset-product {level=1}
$P$ と $Q$ をポーズセットとします。 $p \le p'$、$q \le q'$の場合は$P \times Q$を$(p, q) \le (p', q')$でご注文ください。 2 つの投影を使用した $P \times Q$ が、$\mathsf{Pos}$ の $P$ と $Q$ の積であることを示します。 $P$と$Q$が合計注文の場合は合計注文になりますか？
:::

::: exercise exr:lim-z-equalizer {level=1}
$f, g \colon \mathbb{Z} \to \mathbb{Z}$を準同型$f(n) = 4n$と$g(n) = 10n$とする。 $\mathsf{Ab}$ でイコライザーとコイコライザーを見つけます。 2 つの準同型 $\mathbb{Z} \to \mathbb{Z}$ のイコライザーは常に $\{0\}$ または $\mathbb{Z}$ であることを示します。
:::

::: exercise exr:lim-sets-two-three {level=1}
$X$ に $2$ 要素があり、$Y$ に $3$ 要素があるものとします。 $\mathsf{Set}$には、$X$と$Y$の余積と積を書きます。 $4$ 要素を含むセット $Z$ について、マップ $X \sqcup Y \to Z$ とマップのペア $X \to Z$、$Y \to Z$ を数え、2 つの数値が一致する理由を説明します。
:::

::: exercise exr:lim-mono-kernel-pair {level=2}
$f \colon X \to Y$ を射とします。 2 辺が $1_X$、$1_X$、他の 2 辺が $f$、$f$ である正方形がプルバック正方形である場合、$f$ が単型であることを示します。 $\mathsf{Set}$ では、$f$ が単射的でない場合に、$f$ 自体に沿ったプルバックを記述します。
:::

::: exercise exr:lim-cring-coproduct {level=2}
$A$ と $B$ を可換リングとする。概要として、乗算 $(a \otimes b)(a' \otimes b') = a a' \otimes b b'$ とマップ $a \mapsto a \otimes 1$ および $b \mapsto 1 \otimes b$ を備えた $A \otimes_{\mathbb{Z}} B$ が、$\mathsf{CRing}$ の $A$ と $B$ の余積であることを示します。 $\mathbb{Z}[x]$ と $\mathbb{Z}[y]$ の余積、および $\mathbb{Z}/2$ と $\mathbb{Z}/3$ の余積を求めます。
:::

::: exercise exr:lim-divisibility-lattice {level=2}
$\mathbb{N} = \{0, 1, 2, \dots\}$ を割り算で注文します。このポセットが完全な格子であることを示します。すべての素数族の積と余積、および空の族の積と余積を求めます。
:::

::: exercise exr:lim-grp-coproduct {level=2}
$U \colon \mathsf{Grp} \to \mathsf{Set}$ を忘却関手とし、$\iota_1, \iota_2 \colon \mathbb{Z} \to \mathbb{Z} \ast \mathbb{Z}$ を余積の包含とします。 $U(\iota_1)$ と $U(\iota_2)$ によって与えられる写像 $U(\mathbb{Z}) \sqcup U(\mathbb{Z}) \to U(\mathbb{Z} \ast \mathbb{Z})$ が単射的でも全射的でもないことを示します。したがって、$U$ はバイナリ余積を保存しません。
:::

::: exercise exr:lim-wedge-pushout {level=2}
$X$ と $Y$ を点 $x_0$ と $y_0$ を持つスペースとします。 $X \sqcup Y$ からの商トポロジーを使用したウェッジ和 $X \vee Y$ が、イメージ $x_0$ および $y_0$ を持つマップ $\{\ast\} \to X$ および $\{\ast\} \to Y$ の $\mathsf{Top}$ でのプッシュアウトであることを証明します。素和集合と商空間の普遍的な性質を使用します。
:::

::: exercise exr:lim-colimits-construction {level=3}
@thm:lim-products-equalizers の双対を証明します。セットによってインデックス付けされたファミリーのすべての余積とすべての等化器を含むカテゴリは共完全です。 2 つの射 $\coprod_{u \colon i \to j} D(i) \to \coprod_i D(i)$ を書き留めて、それらの等化器の普遍的性質を確認してください。 $\mathsf{Set}$ の場合は、結果を @prop:lim-set と比較します。
:::

::: exercise exr:lim-hom-colimits {level=3}
$\mathcal{C}$ を局所的に小さいものとし、$X$ をオブジェクトとし、$(S, s)$ をダイアグラム $D \colon J \to \mathcal{C}$ の限界とする。マップ $h \mapsto (h \circ s_i)_i$ が $\operatorname{Hom}(S, X)$ から $\lim_i \operatorname{Hom}(D(i), X)$ への全単射であることを証明します。 $\operatorname{Hom}(-, X) \colon \mathcal{C}^{\mathrm{op}} \to \mathsf{Set}$ が $\mathcal{C}$ のコリミットを $\mathsf{Set}$ のリミットに送信すると推測します。これはグループの等化器について何を意味するのでしょうか?
:::

::: exercise exr:lim-pushout-pasting {level=3}
プッシュアウトの貼り付け補題、@prop:lim-pasting の双対を述べて証明します。 $A \to B$、$A \to C$、$C \to E$ を空間のマップとする。補題を使用して、$B$ を $A$ に沿って $C$ に接着し、その結果を $C$ に沿って $E$ に接着すると、$A$ に沿って $B$ から $E$ を接着するのと同じスペースが得られることを示します。
:::

::: exercise exr:lim-filtered-groups {level=3}
$J$ を小さくフィルター処理したものとし、$D \colon J \to \mathsf{Grp}$ を図とします。 @prop:lim-filtered-set のように、$S$ を基礎となるセットの限界とします。

1. $u \colon i \to k$ および $v \colon j \to k$ に対する $[i, x] \cdot [j, y] = [k, D(u)(x) \, D(v)(y)]$ が、$S$ に関する明確に定義された群法則であることを示します。
2. この法則による $S$ が $\mathsf{Grp}$ の $D$ の限界であること、および忘却関手によってフィルター処理された限界が作成されることを示します。
3. パート 2 を使用して、アーベル群の連鎖の結合がアーベルであることを示します。有限群の連鎖の結合が有限である必要がないことを示す例を挙げてください。
:::

::: exercise exr:lim-fields-square {level=3}
$\mathbb{F}_4$ を $4$ 要素を持つフィールドとします。 Show that in the category of fields there is no product of $\mathbb{F}_4$ with itself. Count the homomorphisms $\mathbb{F}_4 \to \mathbb{F}_4$, and compare the homomorphisms from $\mathbb{F}_4$ to a product with the pairs of homomorphisms into the two factors.なぜここでは @prop:lim-fields の議論が機能しないのでしょうか?
:::

::: exercise exr:lim-kan {level=4 source=kan1958}
Kan described limits through the diagonal functor $\Delta \colon \mathcal{C} \to [J, \mathcal{C}]$, which sends $T$ to the constant functor $\Delta T$.

1. Show that $\Delta$ is a functor, and that the cones over $D$ with apex $T$ are the natural transformations $\Delta T \Rightarrow D$.
2. Assume that each diagram $D$ of shape $J$ has a limit. Show that $D \mapsto \lim D$ extends to a functor $[J, \mathcal{C}] \to \mathcal{C}$, and that the bijection $\operatorname{Hom}(T, \lim D) \cong \operatorname{Hom}(\Delta T, D)$ is natural in $T$ and in $D$.
3. Describe the functor of part 2 for $J$ the discrete category with two objects, and for $J$ the parallel pair, with $\mathcal{C} = \mathsf{Set}$.

Chapter 6 calls this bijection an adjunction: the limit functor is right adjoint to $\Delta$.
:::

::: exercise exr:lim-compactly-generated {level=4 source=riehl2016}
コンパクトなハウスドルフ空間 $K$ からの連続写像 $u \colon K \to X$ ごとに $u^{-1}(A)$ が閉じられるときと正確にサブセット $A \subseteq X$ が閉じられるときにコンパクトに生成される空間 $X$ を呼び出します。 Let $\mathsf{CG}$ be the full subcategory of $\mathsf{Top}$ of these spaces.概要:

1. コンパクトに生成された空間のダイアグラムの $\mathsf{Top}$ のコリミットがコンパクトに生成されるため、$\mathsf{CG}$ は $\mathsf{Top}$ のコリミットと共完全であることを示します。
2. 空間 $X$ の場合、$kX$ を、すべての $u^{-1}(A)$ が閉じられるように、閉じた集合 $A$ を持つ集合 $X$ とします。 $kX$ がコンパクトに生成されていること、アイデンティティ $kX \to X$ が連続的であること、コンパクトに生成された空間から $X$ へのすべての連続マップが $kX$ に連続していることを示します。
3. $\mathsf{Top}$ の $D$ の制限に $k$ に等しい $D$ の制限が適用されて、$\mathsf{CG}$ が完了すると推測します。
:::

::: exercise exr:lim-coeq-compute {level=2 compute=true}
$f, g \colon \{0, \dots, 4\} \to \{0, \dots, 7\}$ がテーブル $f = (0, 1, 2, 3, 4)$ および $g = (1, 2, 0, 5, 6)$ によって与えられるものとします。

1. $f$ と $g$ のコイコライザーを手動で見つけます。クラスをリストします。テスト `TestCoequalizerFiveToEight` と同様に、`Coequalizer(8, f, g)` を実行して比較します。
2. $A = \{0, 1\}$、$B = \{0\}$、$C = \{0, 1, 2\}$、$f = (0, 0)$、$g = (0, 2)$とします。 $f$ と $g$ のプッシュアウトを手動で求め、`Pushout(1, 3, f, g)` と比較します。
3. パート 1 の $g$ を変更して、コイコライザーが正確に $3$ クラスを持つようにし、プログラムで確認します。
:::

::: exercise exr:lim-lean-terminal {level=2 lean=true}
Mathlib では、`IsTerminal T` は、`T` が端末オブジェクトであることを示します。 `hT : IsTerminal T` の場合、射 `hT.from X : X ⟶ T` は `T` への射であり、`hT.hom_ext f g` は 2 つの射 `f g : X ⟶ T` が等しいことを証明します。次の 2 つの名前を使用して、端末オブジェクトの @prop:lim-terminal-unique を証明します。

```lean
import Mathlib.CategoryTheory.Limits.Shapes.IsTerminal
open CategoryTheory Limits

example {C : Type*} [Category C] {T T' : C} (hT : IsTerminal T) (hT' : IsTerminal T') : T ≅ T' where
  hom := sorry
  inv := sorry
  hom_inv_id := sorry
  inv_hom_id := sorry
```

次に、`IsTerminal.uniqueUpToIso` による 1 行の証明を見つけます。
:::

::: lean exr:lim-lean-terminal
:::

## それについて話してください

- グループ、リング、およびスペースの積は、以前の巻で 3 回定義されました。 @def:lim-product が何を追加するのか、そしてそれが私たちに何を教えてくれないのかを友人に説明してください。それは、製品が存在することや、その要素が何であるかを示しているわけではありません。
- 準同型写像のカーネルはイコライザーであり、商グループはコイコライザーです。 A3 と G1 の他のどの構造が限界または限界であり、またどの形状ですか?
- 可換環のカテゴリには制限がすべてあるのに、体のカテゴリには制限がほとんどないのはなぜですか?リングにはできてフィールドにはできないことについて話し合います。
- 忘却関手 $\mathsf{Top} \to \mathsf{Set}$ は、すべての制限と限界を保持しますが、何も作成しません。空間がその点の集合によってどの程度決定されるかについて、これが何を物語っているかについて議論してください。
- 小規模プロジェクト: `finlim` パッケージを使用して、極限とコリミットの両方が 1 つの要素を持つ並列ペア上の有限集合の図を見つけます。次に、極限が空で、コリミットに 1 つの要素があるものを見つけます。
