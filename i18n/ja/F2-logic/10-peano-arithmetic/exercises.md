---
title: 演習
---

::: exercise exr:pa-numerals {level=1}
$\mathsf{Q}$ で作業し、各ステップで公理に名前を付けます。

1. $\bar{2} + \bar{2} = \bar{4}$ と $\bar{2} \cdot \bar{2} = \bar{4}$ を導出します。
2. $\bar{1} \neq \bar{3}$を導き出します。
3. Q8 の証人 $z$ を使用して、$\bar{1} < \bar{3}$ を導き出します。
:::

::: exercise exr:pa-bounded {level=1}
1. 次の式のうちどれが有界ですか? $\exists y < x \; (y \cdot y = x)$; $\forall y \, (y < x \to y + y < x + x)$; $\exists y < y \; (x = y)$; $\exists y \, (x < y)$。
2. 次のような制限された数式を作成します。 $x$ は $y$ を除算します。 $x$ は正方形です。 $z$ は、$x$ と $y$ の最大公約数です。
3. $\mathsf{Q} \vdash \exists y < \bar{5} \; (y \cdot y = \bar{9})$ を示すには、@prop:pa-delta-zero-absolute を使用します。
:::

::: exercise exr:pa-periodic {level=1}
$\mathbb{N}$ のこれらのサブセットのうち、ある時点から周期的になるものはどれですか? $\mathfrak{N}_+$ で定義できるものはどれですか?

1. $3$ の倍数。
2. 10 進数の最後の桁が $7$ である数値。
3. 素数。
4. $\{0, 1, 5\} \cup \{ n : n \geq 10 \}$。
5. $2$の力。
:::

::: exercise exr:pa-successor {level=2}
1. $x$ の帰納法で $\mathsf{PA} \vdash S(x) \neq x$ を証明します。
2. $\mathsf{PA} \vdash x + y = x \to y = 0$ と $\mathsf{PA} \vdash x + y = 0 \to (x = 0 \wedge y = 0)$ を証明します。
3. $\mathsf{Q}$ は $x + y = x \to y = 0$ を証明しないことを示します。
:::

::: exercise exr:pa-q-model {level=2}
$\mathfrak{M}$ を @prop:pa-q-not-commutative の $\mathsf{Q}$ のモデルとします。

1. $x = a$ と $y = 3$、および $x = 2$ と $y = b$ については、Q7 を確認してください。
2. $\mathfrak{M}$ は $\forall x \, (0 + x = x)$ を満たしますか? $\forall x \, \forall y \, (x \cdot y = y \cdot x)$を満たすか?
3. $\mathfrak{M}$ が $\mathrm{I}_\varphi$ を満たさないような式 $\varphi(x, y)$ を見つけます。
:::

::: exercise exr:pa-sigma-one {level=2}
1. $\sigma$ を $\Sigma_1$ 文 $\exists x \, (x \cdot x = \bar{2} \cdot x + \bar{8})$ とします。 $\mathsf{Q} \vdash \sigma$を見せて証言してください。
2. 文 $\exists x \, (S(x) = x)$ は $\Sigma_1$ であり、$\mathfrak{N}$ では false になります。 $\mathsf{Q}$ がその否定を証明しないことを示します。
3. $\mathsf{PA}$ は否定を証明しますか?
:::

::: exercise exr:pa-no-sup {level=2}
$\mathfrak{M}$を$\mathsf{PA}$の非標準モデルとする。

1. 標準部分には $M$ の最小上限がないことを示します。各非標準の上限 $c$ には、より小さい上限があります。
2. 非標準要素のセットに最小要素がないことを示します。
3. パート 2 が @prop:pa-least-number と矛盾しないのはなぜですか?
:::

::: exercise exr:pa-descending {level=2}
$c$ を $\mathsf{PA}$ のモデルの非標準要素とする。

1. 非標準要素のシーケンス $c = c_0 > c_1 > c_2 > \dots$ を、それぞれ以前よりも下のブロックに構築します。
2. 要素のシーケンス $c < c_1' < c_2' < \dots$ を構築します。各要素は、前のものよりも上位のブロックにあります。
3. $\mathbb{N}$ では、厳密に減少する各シーケンスは有限です。 $\mathfrak{M}$ では、この事実の証明のどの部分が失敗していますか?
:::

::: exercise exr:pa-goodstein-hand {level=2}
1. $35$ および $100$ は遺伝ベースの $2$ 表記法で書きます。
2. $5$ からグッドスタイン数列の最初の 4 項を計算します。
3. $m$ からのシーケンスが各 $m \geq 4$ の $g_1 > g_0$ を満たすことを示します。
:::

::: exercise exr:pa-compute {level=2 compute=true}
example/F2/arith の関数 `Goodstein`、`Hereditary`、`Sat` を使用します。

1. $1$、$2$、$3$ から最後までのシーケンスと、$4$ からの最初の $20$ 項を、それぞれ現在のベースでの遺伝表記で出力します。
2. $4$ からのシーケンスのどのステップから $10^4$ より上の項がありますか? $10^5$以上？
3. `Sat` を使用して、$\forall y < x \; \forall z < x \; \neg (y \cdot z = x)$ を満たす $x < 100$ をリストします。リストに $0$ と $1$ が含まれているのはなぜですか?
:::

::: exercise exr:pa-arith-laws {level=3}
$\mathsf{PA}$ の @prop:pa-add-commutative と @prop:pa-order の残りの部分を証明します。

1. キャンセル: $x + z = y + z \to x = y$。
2. 乗算の法則: $x \cdot (y + z) = x \cdot y + x \cdot z$、$0 \cdot x = 0$、$S(x) \cdot y = x \cdot y + y$、$x \cdot y = y \cdot x$、および $(x \cdot y) \cdot z = x \cdot (y \cdot z)$ (各ステップで以前のものを使用する順序)。
3. @prop:pa-orderのパート5。
:::

::: exercise exr:pa-underspill {level=3}
$\mathfrak{M}$ を $\mathsf{PA}$ の非標準モデルとし、$\varphi(x, \bar{b})$ をパラメータ付きの式とします。

1. *アンダースピル*を証明します: $\varphi$ が各非標準要素で成り立つ場合、$\varphi$ が各 $a \geq \bar{n}$ で成り立つような $n \in \mathbb{N}$ が存在します。
2. $\varphi$ が任意の大きな標準要素で成り立つ場合、それはいくつかの非標準要素でも成り立つことを示します。ヒント: $\exists y \, (x \leq y \wedge \varphi(y, \bar{b}))$ にオーバースピルを適用します。
:::

::: exercise exr:pa-nonstandard-prime {level=3}
$\mathfrak{M}$ を $\mathsf{PA}$ の非標準モデルとし、$\pi(x)$ を @sec:pa-proves の「$x$ は素数」の有界式とします。

1. 各 $n \in \mathbb{N}$ の $\mathfrak{M} \models \exists p \, (\bar{n} < p \wedge \pi(p))$ を表示します。
2. @thm:pa-overspill を使用して、$\mathfrak{M} \models \pi[p]$ を持つ非標準の $p$ を検索します。
3. $p$ には $1$ と $p$ 以外の $\mathfrak{M}$ に約数がないこと、および $p$ が $n \geq 2$ を含む標準の $\bar{n}$ で割り切れないことを示します。
:::

::: exercise exr:pa-divisible-induction {level=3}
1. $x$ の帰納法により、$\mathsf{PA}$ で $\forall x \, \exists y \, (y \neq 0 \wedge \forall z \, ((z \neq 0 \wedge z \leq x) \to \exists w \, (z \cdot w = y)))$ を証明します。
2. 非標準の $x$ を含むパート 1 を使用して、こぼれることなく @prop:pa-divisible-element の 2 番目の校正を実行します。
3. $d$ を @prop:pa-divisible-element と同様にします。要素 $d + \bar{1}$、$2d + \bar{1}$、$3d + \bar{1}$ には、$\bar{1}$ を除いて標準約数がないことを示します。
:::

::: exercise exr:pa-order-only {level=3}
$\operatorname{Th}(\mathbb{N}, <)$ の非標準モデルの注文には、タイプが @thm:pa-order-type である必要はありません。

1. @exr:dfn-ehrenfeucht を使用して、$\mathbb{N} + \mathbb{Z}$ が非標準ブロックを 1 つだけ含む $\operatorname{Th}(\mathbb{N}, <)$ のモデルであることを示します。
2. 加算を使用する @thm:pa-order-type の証明のステップに名前を付け、$\mathbb{N} + \mathbb{Z}$ で失敗するステップを言います。
3. $\mathbb{N} + \mathbb{Z} + \mathbb{Z}$も$\operatorname{Th}(\mathbb{N}, <)$のモデルですか？理由を述べてください。
:::

::: exercise exr:pa-paris-harrington {level=4 source=paris1977}
[@paris1977] は、@sec:pa-independent の強化された有限ラムジー定理が $\mathsf{PA}$ では証明できないことを証明します。簡単な半分を証明する: コンパクトさによって無限のラムジー定理から強化された定理を導き出します。一部の $n$、$k$、および $m$ では $N$ が機能せず、それぞれの $N$ に悪いカラーリングが適用されるとします。 @thm:lsk-compactness または [[konig-lemma|König の補題]] を使用して、1 色の大きなセットを使用せずに、$\mathbb{N}$ の $n$ 要素サブセットのカラーリングを構築します。
:::

::: exercise exr:pa-kirby-paris {level=4 source=kirby1982}
[@kirby1982] は @thm:pa-goodstein のパート 2 を証明します。 $\varepsilon_0$ 以下の順序数、$\omega^{\alpha} = \alpha$ の最小順序数 $\alpha$ を使用してパート 1 の証明を読みます。最初の 5 つの項について $4$ からのシーケンスの各項の順序数を書き出し、順序数が減少することを示します。次に、論文の後に、なぜ $\mathsf{PA}$ で証明が実行できないのかを説明してください。
:::

::: exercise exr:pa-tennenbaum {level=4 source=kaye1991}
[@kaye1991] は @thm:pa-tennenbaum を証明します。その証明に従って追加してください。共通要素を持たない自然数の 2 つの集合 $A$ と $B$ は、決定可能な集合に $A$ が含まれておらず、$B$ が欠落している場合、*計算上分離不可能*です。このようなセットを取得し、オーバースピルを使用して、$n$ 番目の素数が $c$ を除算する $n$ のセット $C$ に $A$ が含まれ、$B$ が含まれないような要素 $c$ を見つけます。 $+^{\mathfrak{M}}$ のプログラムが $C$ を決定することを示します。
:::
