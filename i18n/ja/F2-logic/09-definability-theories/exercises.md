---
title: 演習
---

::: exercise exr:dfn-small-definable {level=1}
1. $\{0, 1, 2, 3\}$ の各サブセットが $(\{0, 1, 2, 3\}, <)$ で定義可能であることを示します。
2. $C_4$ を、頂点 $0, 1, 2, 3$ と、$i$ と $i + 1$ の間の辺 ($4$ を法とする) を持つグラフとします。 $\emptyset$ と $\{0, 1, 2, 3\}$ が $C_4$ で定義できる唯一のサブセットであることを示します。ヒント: @thm:dfn-automorphism。
3. $C_4$ の頂点のどのサブセットが、頂点 $0$ をパラメータとして定義できますか?
:::

::: exercise exr:dfn-which-complete {level=1}
次の理論のうち、完全なものはどれですか?それぞれの答えに理由を付けてください。

1. $\operatorname{Th}(\mathbb{Z}, <)$。
2. 線形次数の理論。
3. 空の言語の $\operatorname{Cn}(\{ \forall x \, \forall y \, (x = y) \})$。
4. 空の言語の $\operatorname{Cn}(\emptyset)$。
5. $\mathrm{ACF}_3$。
6. 特性 $0$ の場の理論。
:::

::: exercise exr:dfn-two-rounds {level=1}
$(\mathbb{Z}, <)$ と $(\mathbb{Q}, <)$ でエーレンフォイシュト フライセ ゲームをプレイしてください。

1. Duplicator が $2$ ラウンドのゲームに勝つ戦略を教えてください。
2. スポイラーが $3$ ラウンドのゲームに勝つための戦略を教えてください。
3. 一方の構造では true、もう一方の構造では false である数量詞ランク $3$ の文を見つけて、それをスポイラーの動きと比較します。
:::

::: exercise exr:dfn-real-order {level=2}
セット $\{0\}$ および $\{1\}$ とリレーション $\{ (a, b) : a \leq b \}$ が $(\mathbb{R}, +, \cdot)$ で定義可能であることを示します。ヒント: 実数が正方形の場合、正確には $\geq 0$ になります。 $(\mathbb{R}, +, \cdot)$ の各自己同型は順序を保っていると推測します。
:::

::: exercise exr:dfn-evens-z {level=2}
偶数のセットは、$(\mathbb{Z}, <)$ ではパラメータなしでは定義できず、$(\mathbb{Z}, +)$ ではパラメータなしでは定義可能であることを示します。 $(\mathbb{Z}, <)$ でパラメーターなしで定義できる $\mathbb{Z}$ のサブセットはどれですか?
:::

::: exercise exr:dfn-infinite-sets {level=2}
$\mathcal{L}$ を空の言語とすることで、構造体は空ではないセットとなり、数式は $=$ のみを使用します。 $T = \operatorname{Cn}(\{ \lambda_n : n \geq 1 \})$ とします。ここで、$\lambda_n$ は、少なくとも $n$ 要素があることを示します。 $T$ が各無限サイズでカテゴリカルであること、および $T$ が完全であることを示します。 $\operatorname{Th}(\mathbb{N})$ をこの言語で説明してください。
:::

::: exercise exr:dfn-z-plus-z {level=2}
$\mathbb{Z} + \mathbb{Z}$ を $\{0, 1\} \times \mathbb{Z}$ での順序とし、$i < j$ の場合は $(i, a) < (j, b)$、または $i = j$ と $a < b$ になります。 $(\mathbb{Z}, <)$ を 2 つずつ並べたものです。 Duplicator が、$n$ ごとに、$(\mathbb{Z}, <)$ および $\mathbb{Z} + \mathbb{Z}$ での $n$ ラウンドのゲームに勝つことを示します。ヒント: @prop:dfn-linear-orders-rank の距離戦略を適応させ、異なるコピーの 2 つのポイントを遠く離れたものとして扱います。 $(\mathbb{Z}, <) \equiv \mathbb{Z} + \mathbb{Z}$ であると推測します。
:::

::: exercise exr:dfn-finite-structure {level=2}
$\mathcal{L}$ を有限言語、$\mathfrak{A}$ を有限構造とする。 $\mathfrak{B} \cong \mathfrak{A}$ の場合に限り、構造 $\mathfrak{B}$ が $\sigma$ を満たすような文 $\sigma$ を見つけます。 $\operatorname{Th}(\mathfrak{A})$ の各モデルは $\mathfrak{A}$ と同型であり、要素的に等価な 2 つの有限構造は同型であると推定します。
:::

::: exercise exr:dfn-z-not-categorical {level=2}
$\operatorname{Th}(\mathbb{Z}, <)$ が可算カテゴリカルではないことを示します。ヒント: @exr:dfn-z-plus-z を使用してください。なぜこれは $\operatorname{Th}(\mathbb{Z}, <)$ が完全であるという事実と矛盾しないのでしょうか?
:::

::: exercise exr:dfn-compute {level=2 compute=true}
example/F2/efgame の `Winner`、`Rank`、`Table` を使用して、$1 \leq m, k \leq 9$ について、$L_m$ と $L_k$ での $n$ ラウンドのゲームに Duplicator が勝つ最大の $n \leq 4$ を計算します。表を印刷し、$m \neq k$ の場合の $(m, k)$ のエントリの式を見つけます。 @prop:dfn-linear-orders-rank、@exr:dfn-linear-orders-sharpと比較してください。次に、$4$ 頂点とサイクル $C_4$ を持つパス上の $2$ ラウンドのゲームの勝者をグラフとして計算します。
:::

::: exercise exr:dfn-embed-q {level=3}
$(A, <)$ を可算線形次数とする。 $h(a) < h(a')$ の場合に限り、$a < a'$ を伴う単射写像 $h \colon A \to \mathbb{Q}$ が存在することを示します。ヒント: @thm:dfn-cantor の証明の 4 番目のステップのみを使用します。
:::

::: exercise exr:dfn-dlo-completions {level=3}
$T_0$ を、端点に条件のない、少なくとも 2 つの要素を持つ密な線形次数の理論とします。

1. $T_0$ の可算モデルが $\mathbb{Q} \cap (0, 1)$、$\mathbb{Q} \cap [0, 1)$、$\mathbb{Q} \cap (0, 1]$、$\mathbb{Q} \cap [0, 1]$ のいずれかと同型であることを示します。
2. $T_0$ には完全な拡張子が 4 つあると推測し、それぞれを抽出する文を与えます。
:::

::: exercise exr:dfn-linear-orders-sharp {level=3}
$L_m$ を @prop:dfn-linear-orders-rank のように $\{1, \dots, m\}$ の順序とします。 $m < 2^n - 1$ と $m \neq k$ の場合、スポイラーが $L_m$ と $L_k$ での $n$ ラウンドのゲームに勝つことを示します。ヒント: @prop:dfn-linear-orders-rank の証明のように、点 $0$ と $m + 1$ を追加します。 $n$ で帰納法によって証明します。端が一致している 2 つの区間 $[u, v]$ と $[u', v']$ の長さが $g = v - u$ と $g' = v' - u'$ で、$g \neq g'$ と $\min(g, g') < 2^n$ である場合、スポイラーはその中でプレイされた $n$ ラウンドで勝ちます。ステップでは、スポイラーを長めの間隔で再生させます。
:::

::: exercise exr:dfn-infinite-sets-qe {level=3}
$T$を@exr:dfn-infinite-setsの理論とする。 $T$ に量化子の削除があることを示します。ヒント: @lem:dfn-qe-one と同様に、式 $y = x_i$ と $\neg y = x_i$ の結合から $\exists y$ を削除するだけで十分です。パラメーターを含む無限集合の定義可能な部分集合は、有限集合とその補集合であると推定します。
:::

::: exercise exr:dfn-ax-frobenius {level=3}
$p$ を素数とする。

1. $\mathrm{ACF}_2$ では true、$\mathbb{C}$ では false となる文を見つけます。したがって、@lem:dfn-lefschetz では、「無限に多くの素数」を「1 つの素数」に置き換えることはできません。
2. $x \mapsto x^p$ が $K_p$ のそれ自体への単射写像であることを示します。ヒント: 特性 $p$ の $(a - b)^p = a^p - b^p$。 @lem:dfn-ax-closure から、$K_p$ の各要素には $p$ 番目のルートがあることが推測されます。
3. $\mathbb{F}_p(t)$ を、$\mathbb{F}_p$ の係数を持つ $t$ の有理関数のフィールドとします。 $x \mapsto x^p$ が $\mathbb{F}_p(t)$ に対して単射的であり、$t$ がそのイメージ内にないことを示します。
:::

::: exercise exr:dfn-vaught {level=4 source=vaught1954}
[@vaught1954] のテストのステートメントを読み、その仮説を @thm:dfn-vaught と比較します。テストを使用して次のことを証明します。 $\mathcal{L} = \{<, P\}$ と $P$ を単項関係シンボルとし、$T$ を $<$ が端点のない密な線形順序であるとします。 $T$ は、任意の 2 つの要素の間に、$P$ にある要素と $P$ にない要素があるとも言います。 $P$ を維持する前後の引数によって、$T$ が可算カテゴリカルであること、および $T$ が完全であることを示します。
:::

::: exercise exr:dfn-ehrenfeucht {level=4 source=ehrenfeucht1961}
[@ehrenfeucht1961] はゲームによって基本的な同等性を証明します。このように 2 つの結果を証明するには、@thm:dfn-ef を使用します。

1. エンドポイントのない 2 つの密な線形順序は、@thm:dfn-cantor を使用しない限り、基本的に同等です。
2. $\mathbb{N} + \mathbb{Z}$ を $(\mathbb{N}, <)$ のコピーの後に $(\mathbb{Z}, <)$ のコピーを続けるものとします。 $(\mathbb{N}, <) \equiv \mathbb{N} + \mathbb{Z}$ を表示します。これは、最初の無限ブロックまでの非標準算術モデルの順序型であり、第 10 章で戻ります。
:::

::: exercise exr:dfn-langford {level=4 source=langford1926}
[@langford1926] は、密な注文の量化子を排除します。このメソッドをエンドポイントを含むオーダーに引き継ぎます。 $T$ を、2 つのエンドポイントの定数 $b$ および $e$ を持つ言語 $\{<, b, e\}$ での、最小要素と最大要素を持つ密な線形順序の理論とします。 $b$ と $e$ を追加境界として使用する @alg:dfn-dlo-qe の方法により、$T$ に量化子の削除があることを示します。定数を使用しない場合、式 $\forall y \, (x = y \vee x < y)$ は、$T$ では量化子を使用しない式と同等ではないことを示します。
:::
