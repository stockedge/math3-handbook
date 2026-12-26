---
title: 加算と乗算
---

2 つの自然数の合計は 2 つの素な集合の要素を一緒に数え、その積はペアを数えます。同じ定義が 2 つの基数に対して機能します。このセクションでは、それらを与え、法則を証明し、明示的な全単射を伴う $\aleph_0 + \aleph_0 = \aleph_0 \cdot \aleph_0 = \aleph_0$ を示します。

## 定義

2 つのセット $A$ と $B$ は要素を共有する可能性があるため、最初にそれらを素にします。 @fig:crd-disjoint-union が示すように、セット $A \times \{0\}$ および $B \times \{1\}$ は、共通の要素を持たない $A$ および $B$ のコピーです。

::: figure fig:crd-disjoint-union {fig=f3-crd-disjoint-union width=0.85}
素の共用体のサイズとしての合計 $\kappa + \lambda$。セット $A$ と $B$ は点 $c$ を共有するため、それらの和集合は 6 点になります。コピー $A \times \{0\}$ と $B \times \{1\}$ は互いに素であり、それらの結合には $3 + 4 = 7$ ポイントがあります。
:::

::: definition def:crd-sum (2 つの基数の合計)
基数 $\kappa$ と $\lambda$ の場合、合計は次のようになります。

$$
\kappa + \lambda = |(\kappa \times \{0\}) \cup (\lambda \times \{1\})|。
$$

この演算は**基本的な加算**です。
:::

::: lean def:crd-sum
:::

::: definition def:crd-product (二人の枢機卿の積)
枢機卿 $\kappa$ および $\lambda$ の場合、製品は $\kappa \cdot \lambda = |\kappa \times \lambda|$ です。この演算は**基数乗算**です。
:::

::: lean def:crd-product
:::

どちらのセットも順序が良く、選択の余地はありません。セット $(\kappa \times \{0\}) \cup (\lambda \times \{1\})$ は、第 5 章の順序付けられた合計であり、$\kappa$ のコピーが最初に配置されます。製品 $\kappa \times \lambda$ の辞書順は @prop:wo-lex-product です。つまり二人の枢機卿が存在するのです。順順序数として、これらの整数には第 5 章の $\kappa + \lambda$ および $\lambda \cdot \kappa$ 型があり、基数はこれらの順順序数のサイズです。

::: pitfall
この章では、枢機卿間の $+$ と $\cdot$ は @def:crd-sum と @def:crd-product の演算であり、$\kappa^\lambda$ は @def:crd-power のパワーです。第 5 章の順序演算では、同じセットに対して異なる結果が得られます。順序数としては $\omega + 1 \ne 1 + \omega$、基数としては $\aleph_0 + 1 = 1 + \aleph_0 = \aleph_0$。数式に順序演算がある場合、テキストにその旨が記載されています。
:::

定義は使用するセットには依存しません。 $A \approx \kappa$ と $B \approx \lambda$、および $A$ と $B$ が素である場合、各部分の全単射は $A \cup B \approx (\kappa \times \{0\}) \cup (\lambda \times \{1\})$ になります。つまり$|A \cup B| = \kappa + \lambda$。同じく$|A \times B| = \kappa \cdot \lambda$。

有限基数の場合、演算は自然数の演算となります。証明は、$n$: $m + 0 = m$ の帰納法によって行われ、サイズ $m + n$ のセットに要素をもう 1 つ追加すると、サイズ $m + n + 1$ のセットが得られます。 $m \times (n + 1)$ は $m \times n$ と $m \times \{n\}$ の素和集合であるため、積は合計から得られます。

## 法律

::: proposition prop:crd-laws (基本的な算術の法則)
すべての枢機卿 $\kappa$、$\lambda$、および $\mu$:

1. $\kappa + \lambda = \lambda + \kappa$ および $\kappa \cdot \lambda = \lambda \cdot \kappa$;
2. $(\kappa + \lambda) + \mu = \kappa + (\lambda + \mu)$ および $(\kappa \cdot \lambda) \cdot \mu = \kappa \cdot (\lambda \cdot \mu)$;
3. $\kappa \cdot (\lambda + \mu) = \kappa \cdot \lambda + \kappa \cdot \mu$;
4. $\kappa + 0 = \kappa$、$\kappa \cdot 1 = \kappa$、$\kappa \cdot 0 = 0$。
5. $\kappa \le \kappa'$ と $\lambda \le \lambda'$ の場合は、$\kappa + \lambda \le \kappa' + \lambda'$ と $\kappa \cdot \lambda \le \kappa' \cdot \lambda'$。
:::

::: proof
各部分は、定義セット間の全単射または射出に名前を付けます。

1. マップ $(x, 0) \mapsto (x, 1)$、$(y, 1) \mapsto (y, 0)$ は、2 つの素な共用体の全単射です。マップ $(x, y) \mapsto (y, x)$ は、$\kappa \times \lambda$ から $\lambda \times \kappa$ への全単射です。
2. 両方の合計は、$\kappa$、$\lambda$、および $\mu$ の 3 つの互いに素なコピーの和集合のサイズです。 $((x, y), z) \mapsto (x, (y, z))$ は全単射であるため、どちらの製品もトリプルのセットのサイズです。
3. 素の $B$ と $C$ の集合 $\kappa \times (B \cup C)$ は、$\kappa \times B$ と $\kappa \times C$ の素の和集合です。
4. 空のセットは何も追加しません。$\kappa \times 1 = \kappa \times \{0\}$ は $\kappa$ および $\kappa \times \emptyset = \emptyset$ のコピーです。
5. ここでは、$\kappa \subseteq \kappa'$ と $\lambda \subseteq \lambda'$ なので、$\kappa$ と $\lambda$ の各セットは、$\kappa'$ と $\lambda'$ のセットのサブセットになります。 @prop:crd-compare のパート 2 で証明が終了します。
:::

::: lean prop:crd-laws
:::

自然数の 2 つの法則が成り立ちません。キャンセルはありません: $1 + \aleph_0 = 2 + \aleph_0$ の間、$1 \ne 2$。そして、厳密な不平等は存続しません。$1 < 2$ ではなく、$1 + \aleph_0 = 2 + \aleph_0$ です。したがって、無限基数には減算も除算もありません。

## 可算和と積

偶数と奇数は、$\omega$ を結合した $\omega$ の 2 つの素のコピーです。つまり、$\aleph_0 + \aleph_0 = \aleph_0$。この積には、$\omega \times \omega$ から $\omega$ への全単射が必要です。 F1 は $\mathbb{N} \times \mathbb{N}$ を対角線で数えました。次のアルゴリズムは、そのカウントを式として示します。

::: algorithm alg:crd-cantor-pairing (カントールのペアリング機能)
1. 入力: 自然数のペア $(x, y)$
2. $d = x + y$、ペアの対角線を設定します
3. $d(d + 1)/2 + y$を返す
:::

対角線 $0, 1, \dots, d - 1$ は $1 + 2 + \dots + d = d(d + 1)/2$ ペアを保持します。対角線の $d$ では、$(x, y)$ のペアは、小さい 2 番目の座標を持つ $y$ のペア $(d, 0), (d - 1, 1), \dots$ の後に来ます。したがって、3 行目は @fig:crd-pairing のリスト内の $(x, y)$ の場所を示し、マップは $\omega \times \omega$ から $\omega$ への全単射です。パッケージ `examples/F3/pairing` はこれを計算し、その逆関数で $8z + 1$ の平方根から $d$ を求めます。

```go file=examples/F3/pairing/pairing.go region=cantor
d := x + y           // the diagonal of the pair
return d*(d+1)/2 + y // the pairs of earlier diagonals, then y
```

::: figure fig:crd-pairing {fig=f3-crd-pairing width=0.5}
$\omega \times \omega$ の Cantor のペアリング機能。ペアは、$x$ 軸から $y$ 軸まで、対角ごとにリストされます。対角の $x + y = d$ は $d + 1$ ペアを保持し、$(x, y)$ の場所は $d(d + 1)/2 + y$ です。
:::

パッケージのテストでは、各 $z < 10^6$ および $1000 \times 1000$ ペアのグリッド上でマップとその逆が相互に元に戻されることを確認します。つまり、$\aleph_0 \cdot \aleph_0 = \aleph_0$。法律、@prop:crd-laws のパート 5 による、各自然 $n \ge 1$ の $\aleph_0 \cdot n = \aleph_0$ および $\aleph_0 + n = \aleph_0$ から。

::: example ex:crd-rationals (理論的根拠)
それぞれの有理数は $\pm p/q$ で、自然数は $p$ と $q \ge 1$ です。したがって、$\mathbb{Q}$ は $2 \times \omega \times \omega$ のイメージであり、多くても $2 \cdot \aleph_0 \cdot \aleph_0 = \aleph_0$ 要素が整然と並んでいます。 $\omega \subseteq \mathbb{Q}$ として、$|\mathbb{Q}| = \aleph_0$ を取得します。
:::

::: check chk:crd-arithmetic
1. $3 + 4$、$3 \cdot \aleph_0$、$\aleph_0 + \aleph_1$ を基数として計算し、最後に $\aleph_1 \le \aleph_0 + \aleph_1 \le \aleph_1 + \aleph_1$ を計算します。
2. Cantor のリストで $(2, 3)$ の場所と、$12$ の場所でペアを見つけます。
3. 順序数和 $\alpha + 1$ と基数和 $|\alpha| + 1$ が異なるような順序数 $\alpha$ を与えます。
:::
