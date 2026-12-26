---
title: ガロア結合
---

ポセット間の付加は最も単純な付加であり、圏論よりも古いものです。ポセットでは、2 つのオブジェクト間の射は最大 1 つであるため、@def:adj-adjunction の自然性はそれ自体で成立し、三角形の恒等性も成立します。ポセット間の付加は 2 つの単調マップ上の条件であり、それ以上のデータはありません。

::: definition def:adj-galois (ガロア結合)
$P$ と $Q$ を [[partial-order|posets]] とします。 $P$ と $Q$ の間の **ガロア接続** は、次のような単調マップ $f \colon P \to Q$ と $g \colon Q \to P$ のペアです。
$$ f(x) \le y \iff x \le g(y) $$ {#eq:adj-ガロア}
すべての $x \in P$ および $y \in Q$。 $f$ を下位アジョイント、$g$ を上位アジョイントと呼びます。一部の書籍では、順序が逆の $y \le f(x) \iff x \le g(y)$ というマップ $f$ と $g$ が使用されています。このようなペアは、$P$ と反対のポセット $Q^{\mathrm{op}}$ の間のガロア接続です。
:::

::: lean def:adj-galois
:::

ガロア接続は、$P$ と $Q$ のカテゴリ間の付加 $f \dashv g$ です。単位は $x \le g(f(x))$、単位は $f(g(y)) \le y$ となります。ここでは 3 つの例を示します。

1. ※床と天井。※ $i \colon \mathbb{Z} \to \mathbb{R}$を含みます。 $n \in \mathbb{Z}$ および $r \in \mathbb{R}$ の場合、$n \le \lfloor r \rfloor$ の場合は $n \le r$、$\lceil r \rceil \le n$ の場合は $r \le n$ となります。つまり$\lceil - \rceil \dashv i \dashv \lfloor - \rfloor$。
2. *画像。* @sec:adj-gallery のようなセット $f \colon X \to Y$、$f_\ast \dashv f^\ast \dashv \forall_f$ のマップ用。
3. *閉包。* $X$ を位相空間とし、$\mathcal{F}$ をその閉集合のポーズセットとし、$j \colon \mathcal{F} \to \mathcal{P}(X)$ を包含とします。サブセット $A$ および閉セット $C$ の場合、$\overline{A}$ は $A$ を含む最小閉セットであるため、$A \subseteq C$ のときは $\overline{A} \subseteq C$ になります。したがって、クロージャは $j$ に隣接したままになります。

2 つの古典的な接続の順序が逆になります。 $k$ をフィールドとします。 $k[x_1, \dots, x_n]$ の多項式の集合 $S$ については、$V(S) \subseteq k^n$ を共通のゼロの集合とし、集合 $A \subseteq k^n$ については、$I(A)$ を $A$ で消失する多項式の集合とします。次に、$S \subseteq I(A)$ のときはちょうど $A \subseteq V(S)$ になります。どちらの条件も、$S$ の各多項式が $A$ の各点で消滅することを示しています。同様に、$L/K$ を体拡張、$E$ を中間体、$H$ を $K$ 上の $L$ の自己同型のグループとする。次に、$H$ の各要素が $E$ を固定するときに、$E$ が $H$ の固定フィールドに含まれます。これは A5 が研究しているガロア理論とのつながりであり、この概念に名前が付けられました。

## 閉じた要素

::: proposition prop:adj-galois-closure (ガロア結合の閉じた要素)
$f \colon P \to Q$ と $g \colon Q \to P$ をガロア結合とし、$c = g \circ f$ とします。

1. $f \circ g \circ f = f$と$g \circ f \circ g = g$。
2. $c$はモノトーン、$x \le c(x)$と$c(c(x)) = c(x)$はそれぞれ$x$になります。
3. 要素 $x$ と $c(x) = x$ は、要素 $g(y)$ とまったく同じです。要素 $y$ と $f(g(y)) = y$ は、要素 $f(x)$ とまったく同じです。マップ $f$ および $g$ は、これら 2 つのセット間の逆順序同型写像に制限されます。
4. $g(y)$ は、$f(x) \le y$ を含む最大の $x$ であり、$f(x)$ は、$x \le g(y)$ を含む最小の $y$ です。したがって、$f$ と $g$ のそれぞれが他方を決定します。
:::

::: proof
1. $g(y)$ の単位は $g(y) \le g(f(g(y)))$ になります。カウントユニットは$f(g(y)) \le y$となり、$g$は単調なので$g(f(g(y))) \le g(y)$となります。したがって、$g \circ f \circ g = g$。同様に、$f$がモノトーンなので$f(x) \le f(g(f(x)))$、$f(x)$では$x \le g(f(x))$、$f(g(f(x))) \le f(x)$となります。
2. $c$はモノトーンマップの合成、$x \le c(x)$はユニット、$c(c(x)) = g(f(g(f(x)))) = g(f(x))$はパート1によるものです。
3. $c(x) = x$ の場合、$x = g(f(x))$ は $g$ のイメージ内にあります。逆に、パート 1 による $c(g(y)) = g(y)$。2 番目のステートメントは、$f$ と $g$ を交換したものと同じです。閉じた $x$、$g(f(x)) = x$ の場合、および $y = f(x')$、$f(g(y)) = y$ の場合。したがって、$f$ と $g$ は 2 つのセット間の逆全単射であり、どちらも単調です。
4. @eq:adj-galois により、$x$ と $f(x) \le y$ のセットは、$x$ と $x \le g(y)$ のセットとなり、その最大の要素は $g(y)$ になります。 2番目のステートメントも同じです。
:::

::: lean prop:adj-galois-closure
:::

パート 4 までに、モノトーン マップには最大 1 つの上部アジョイントと最大 1 つの下部アジョイントが含まれます。これは、ポーズセットの @thm:adj-unique です。ポセットでは、限界は最大の下限であり、コリミットは最小の上限です。したがって、@thm:adj-preserves-limits は、下位アジョイントは存在するすべての最小上限を保持し、上位アジョイントはすべての最大下限を保持すると言います。たとえば、$f^\ast$ は両側に随伴物があるため、和集合と交差を保持しますが、$f_\ast$ は和集合を保持しますが、交差を保持する必要はありません。完全な格子の場合、サイズ条件なしで逆が成り立ちます。

::: proposition prop:adj-galois-meets (完全な格子間の隣接要素)
$P$ と $Q$ を完全な格子とし、$g \colon Q \to P$ をすべての最大下限を保持する単調マップとします。次に、$g$ は下位随伴を持ちます。
$$ f(x) = \bigwedge \{ y \in Q : x \le g(y) \} . $$
:::

::: proof
$T_x = \{ y : x \le g(y) \}$ にしましょう。 $g$ は最大の下限 $g(f(x)) = \bigwedge_{y \in T_x} g(y)$ を保持するため、$x$ はこれらの要素の下限であるため、$x \le g(f(x))$ になります。 $f(x) \le y$の場合は$x \le g(f(x)) \le g(y)$。 $x \le g(y)$なら$y \in T_x$、つまり$f(x) \le y$。 $x \le x'$ は $T_{x'} \subseteq T_x$ を与えるため、マップ $f$ は単調になります。
:::

::: lean prop:adj-galois-meets
:::

スペースの閉鎖はインスタンスです。 $X$ の閉集合は完全な格子を形成し、包含 $j$ は交差を保持し、式は $A$ を含む閉集合の交差として $\overline{A}$ を与えます。次に、@prop:adj-galois-closure は、G1 の 2 つのクラトフスキー公理、@thm:tsp-closure-axioms、つまり $A \subseteq \overline{A}$ と $\overline{\overline{A}} = \overline{A}$、および $A \subseteq B$ の $\overline{A} \subseteq \overline{B}$ を与えます。 $\varnothing$ が閉じており、2 つの閉じた集合の和集合が閉じているため、他の 2 つの公理が成り立ちます。 $\mathcal{P}(X)$ の閉要素は閉集合です。 @fig:adj-closure は、3 点のあるスペースのこれを示しています。

::: figure fig:adj-closure {fig=f6-adj-closure width=0.85}
クロージャ演算子としての、$3$ 点空間のサブセットの Kuratowski クロージャ。空間 $X = \{1, 2, 3\}$ には、開集合 $\varnothing$、$\{1\}$、$\{1, 2\}$、および $X$ があるため、その閉集合は、$X$、$\{2, 3\}$、$\{3\}$、および $\varnothing$ になります。左: ハッセ図による $X$ のサブセット (閉集合にマークが付けられている)。右: 左側の各サブセット $A$ には、右側のクロージャ $\operatorname{cl}(A)$ への矢印があります。閉包は、閉集合をすべてのサブセットに含めることの左随伴です。つまり、それぞれの閉 $C$ について、$A \subseteq C$ のときの $\operatorname{cl}(A) \subseteq C$ です。プログラムは、$A$ を含む最小閉集合として $\operatorname{cl}(A)$ を計算し、すべてのペアの付加をチェックし、$\operatorname{cl}$ が $\operatorname{cl}(\varnothing) = \varnothing$ および $\operatorname{cl}(A \cup B) = \operatorname{cl}(A) \cup \operatorname{cl}(B)$ と単調で拡張的かつべき等であることをチェックします。
:::

マップ $f \colon X \to Y$ のイメージの場合、$X$ の閉じたサブセットは、ファイバー全体の結合であるセット $f^{-1}(B)$ です。 $Y$ の閉じたサブセットは、$f$ のイメージのサブセットであるセット $f(A)$ です。 @prop:adj-galois-closure のパート 3 では、これら 2 つのファミリーが対応していることが記載されており、@fig:adj-galois では、3 点から 3 点へのマップとしてそれらが示されています。ガロア理論では、パート 3 は主定理の前半であり、閉じた部分群は閉じた中間体に対応します。後半は、有限ガロア拡張では、すべての部分群とすべての中間体が閉じていることを示しています。

::: figure fig:adj-galois {fig=f6-adj-galois width=0.85}
閉じた要素がマークされた、2 つの有限ポーズセット間のガロア接続。 $f(1) = f(2) = a$ および $f(3) = b$ を含むマップ $f \colon \{1, 2, 3\} \to \{a, b, c\}$ は、$\{1, 2, 3\}$ のサブセットから $\{a, b, c\}$ のサブセットに直接イメージ $f_\ast$ を与え、逆イメージ $f^\ast$ を返します。各冪集合はハッセ図によって描かれ、包含物は上に向かっていきます。 $f_\ast$ は $f^\ast$ に隣接したままになります。左側のマーク付きセットは $f^\ast f_\ast (A) = A$ を備えた $A$ で、右側のマーク付きセットは $B$ と $f_\ast f^\ast (B) = B$ です。プログラムは、すべての $64$ ペアについて、$A \subseteq f^\ast(B)$ のときに $f_\ast(A) \subseteq B$ であること、および各サイドに $4$ マークが付けられたセットがあることをチェックします。また、$f_\ast$ が、左側のマークされたセットから右側のマークされたセットへの全単射であり、逆の $f^\ast$ であることもチェックします。
:::

## モノトーンマップの随伴項の計算

@prop:adj-galois-closure のパート 4 はアルゴリズムです。有限ポーズセットの場合、パッケージ `galois` は順序関係によるポーズセット、ブール値のテーブル `Leq`、およびその値のリストによるモノトーン マップを保存します。関数 `LeftAdjoint` は各セット $\{ y : x \le G(y) \}$ の最小要素を検索し、関数 `RightAdjoint` は各セット $\{ x : F(x) \le y \}$ の最大要素を検索します。

::: algorithm alg:adj-galois (有限ポーズセット間の単調マップの下随伴物)
1. 各$x \in P$
2. | $\ell$ を $T_x = \{ y \in Q : x \le G(y) \}$ の最初の要素とし、後続の $y \in T_x$ と $y \le \ell$ のそれぞれに $\ell = y$ を置きます。 $T_x$ が空の場合は停止します。下位随伴はありません。
3. |一部の $y \in T_x$ に $\ell \not\le y$ がある場合、停止: $T_x$ には最小要素がなく、下位随伴要素もありません
4. | $F(x) = \ell$を入れてください
5. すべての $x$ および $y$ について @eq:adj-galois をチェックします。失敗した場合、$G$ は単調ではなく、下位随伴は存在しません。
:::

::: lean alg:adj-galois
:::

ステップ 2 では、$Q$ を 1 回実行し、候補を保持します。 $T_x$ に最小の要素がある場合、ループがそれに一致すると候補はこの要素になり、その後残ります。ステップ 3 では、候補が $T_x$ のすべての下にあることを確認します。各ステップでは $x$ ごとに $O(|Q|)$ の比較がかかり、ステップ 5 では $O(|P| \, |Q|)$ がかかるため、アルゴリズム全体には $O(|P| \, |Q|)$ 時間がかかります。ここがループです。

```go file=examples/F6/galois/galois.go region=left
for x := 0; x < P.N; x++ {
    least := -1
    for y := 0; y < Q.N; y++ {
        if !P.Leq[x][G[y]] {
            continue // y is not in the set {y : x ≤ G(y)}
        }
        if least == -1 || Q.Leq[y][least] {
            least = y
        }
    }
    if least == -1 {
        return nil, false // the set is empty
    }
    for y := 0; y < Q.N; y++ {
        if P.Leq[x][G[y]] && !Q.Leq[least][y] {
            return nil, false // the set has no least element
        }
    }
    F[x] = least
}
if !IsGalois(P, Q, F, G) {
    return nil, false // G is not monotone
}
```

関数 `Closure` は、閉包演算子 $c = G \circ F$ とその閉要素のリストを返します。

```go file=examples/F6/galois/galois.go region=closure
c = make([]int, len(F))
for x := range F {
    c[x] = G[F[x]]
    if c[x] == x {
        closed = append(closed, x)
    }
}
```

テストでは、このセクションの 3 つのインスタンスをチェックします。 `TestFloor` は、$-5$ から $5$ までの整数と、$-5$ から $5$ までの 4 分の $k/4$ を 2 つのチェーンとして受け取ります。床は包含物の上部随伴物として、天井は下位随伴物として検出されます。 `TestImages` は、最大 $4$ 要素を持つセット間の $300$ ランダム マップを取得し、$f^\ast$ の 2 つの随伴として $f_\ast$ と $\forall_f$ を見つけます。 `TestKuratowski` は、$3$ 点上の各 $29$ トポロジを取得し、閉集合を包含する下位随伴として閉包を見つけ、クラトフスキーの公理をチェックします。 `TestFixedPoints` は、ランダム マップについて @prop:adj-galois-closure のパート 3 をチェックします。 `TestNoAdjoint` は、チェーン $0 < 1 < 2$ 上で定数マップ $1$ に随伴要素がないことを確認します。これは、最小要素または最大要素が保持されていないためです。

::: check chk:adj-galois
1. $m \colon \mathbb{Z} \to \mathbb{Z}$ を $3$ と乗算するとします。 $m$ の上位随伴を見つけて、$m$ に下位随伴があるかどうかを判断します。
2. チェーン $0 < 1 < 2$ 上で、上随接を持つ単調マップ $\{0, 1, 2\} \to \{0, 1, 2\}$ はどれですか? @prop:adj-galois-meetsをデュアルで使用します。
3. $f$ については、@fig:adj-galois と同様に、$\{1, 2, 3\}$ と $\{a, b, c\}$ の閉じたサブセットをリストし、$f_\ast$ が $\{1\}$ と $\{2\}$ の共通部分を保持していないことを確認します。
:::
