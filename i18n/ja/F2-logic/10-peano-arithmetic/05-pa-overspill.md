---
title: こぼれ
---

非標準モデルでは、標準部分に $0$ が含まれ、$S$ の下で閉じられますが、これがモデル全体ではありません。帰納図式によれば、どの公式もそれを定義することはできません。このセクションでは、その発言を非標準要素を見つけるためのツールに変えます。

::: theorem thm:pa-overspill (こぼれ)
$\mathfrak{M}$ を $\mathsf{PA}$ の非標準モデルとし、$\varphi(x, y_1, \dots, y_m)$ を公式とし、$b_1, \dots, b_m \in M$ とします。各 $n \in \mathbb{N}$ の $\mathfrak{M} \models \varphi[\bar{n}^{\mathfrak{M}}, \bar{b}]$ の場合、各 $a \leq c$ の $\mathfrak{M} \models \varphi[a, \bar{b}]$ などの非標準の $c$ が存在します。
:::

::: proof
$\psi(x)$ を $\forall z \, (z \leq x \to \varphi(z, \bar{b}))$ とし、パラメーター $\bar{b}$ を指定します。その下の要素は標準 (@prop:pa-standard-initial) であるため、各標準要素は $\psi$ を満たします。 $M$ の各要素が $\psi$ を満たしていれば、規格外の $c$ でも問題ありません。それ以外の場合、最小数の原則 (@prop:pa-least-number) により、$\neg \psi(e)$ を持つ最小要素 $e$ が存在します。次に、$e$ は非標準で、$e \neq 0$ なので、Q3 までに一部の $c$ については $e = S(c)$ になります。 $S$ は標準要素を標準要素にマップするため、要素 $c$ も非標準です。そして、$c < e$ と $e$ が最小であるため、$\psi(c)$ が成り立ちます。したがって、$\varphi$ は各 $a \leq c$ で成立します。
:::

非標準モデルのこの特性は **オーバースピル** と呼ばれます。この名前は、この式が標準部分全体に当てはまり、非標準部分にも波及することを示しています。 @fig:pa-overspill に画像が表示されます。

::: figure fig:pa-overspill {fig=f2-pa-overspill width=0.95}
こぼれます。式 $\varphi$ は、塗りつぶされた点として描かれた各標準番号 $0, 1, 2, \dots$ に当てはまります。 $\mathsf{PA}$ のモデルでは、標準部品の最後で正確に停止できないため、非標準要素 $c$ に達する間隔で保持されます。
:::

::: proposition prop:pa-standard-not-definable (標準部品は定義できません)
$\mathfrak{M}$を$\mathsf{PA}$の非標準モデルとする。 $\mathfrak{M}$ の標準部分は、パラメータがあっても $\mathfrak{M}$ では定義できません。非標準の要素のセットも同様です。
:::

::: proof
$\varphi(x, \bar{b})$ が標準要素で正確に真である場合、@thm:pa-overspill によって非標準要素でも真になります。 $\varphi(x, \bar{b})$ が非標準要素のセットを定義した場合、$\neg \varphi(x, \bar{b})$ は標準部分を定義します。
:::

@lem:pa-blocks によると、非標準要素のセットは空ではなく、最小要素がありません。これは、定義可能な集合についてのみ語る最小数の原則と矛盾しません。同様に、標準パーツは各非標準要素によって境界されますが、最小上限はありません (@exr:pa-no-sup)。 @fig:pa-standard-cut は標準部品とその他の部分の間のカットを示します。

::: figure fig:pa-standard-cut {fig=f2-pa-standard-cut width=0.95}
初期セグメントとしての標準パーツ。左側には$0, 1, 2, \dots$という数字が際限なく続きます。右側では、各非標準要素 $c$ には、やはり非標準である先行要素 $c - 1$ があるため、カット後の最初の要素はなく、それをマークする式もありません。
:::

## オーバースピルのある要素の検索

オーバースピルは、一連の有限ファクトを 1 つの非標準要素に変えます。有限事実は通常、真の $\Sigma_1$ 文であり、$\mathsf{PA}$ から @prop:pa-delta-zero-absolute までの各モデルに当てはまります。

::: proposition prop:pa-divisible-element (すべての標準数で割り切れる要素)
$\mathfrak{M}$を$\mathsf{PA}$の非標準モデルとする。 $\bar{n}^{\mathfrak{M}}$ が $n \geq 1$ ごとに $d$ を分割するような非標準の $d \in M$ があります。
:::

::: proof
$\varphi(x)$を式とします
$$ \exists y \, \bigl( y \neq 0 \wedge \forall z < S(x) \; (z \neq 0 \to \exists w < S(y) \; (z \cdot w = y)) \bigr) , $$
これは、一部の $y \neq 0$ が $1, 2, \dots, x$ で割り切れることを示しています。各 $n \in \mathbb{N}$ について、$\varphi(\bar{n})$ という文は、$\mathfrak{N}$ では true となり、$y = n!$ では真となります。 $\Sigma_1$なので$\mathfrak{M} \models \varphi(\bar{n})$です。 @thm:pa-overspill、一部の非標準 $c$ の場合は $\mathfrak{M} \models \varphi[c]$。 $d$ を $y$ の証人にします。 $n \geq 1$ を備えた各標準の $\bar{n}$ は $c$ の下にあるため、$d$ を分割します。そして、$d$ は非標準です。$d = \bar{m}^{\mathfrak{M}}$ の場合、$\overline{m + 1}$ は $\bar{m}$ を $\mathfrak{M}$ で除算し、@prop:pa-delta-zero-absolute により $m + 1$ は $m \neq 0$ を $\mathbb{N}$ で除算しますが、これは誤りです。
:::

要素 $d + \bar{1}$ には、$\bar{1}$ 以外の標準除数がありません。$\bar{n}$ と $n \geq 2$ が $d$ と $d + \bar{1}$ の両方を除算すると、$\bar{1}$ が除算されます。したがって、非標準モデルには小さな素因数を持たない非標準の数値が含まれます。 @exr:pa-nonstandard-prime も同様に非標準素数を見つけます。

::: check chk:pa-overspill
1. $\mathfrak{M}$ を非標準とし、$d \in M$ を非標準とします。オーバースピルを使用して、一部の非標準 $c$ が $c \cdot c < d$ を満たすことを示します。
2. @prop:pa-divisible-element の証明に $d \neq 0$ が必要なのはなぜですか?
3. 偶数要素のセットは非標準モデルで定義できますか?標準の要素のセットは偶数ですか?
:::
