---
title: プレシーブと表現可能なファンクター
---

関手 $\operatorname{Hom}(-, X)$ は、多くの関手 $\mathcal{C}^{\mathrm{op}} \to \mathsf{Set}$ のうちの 1 つです。このセクションでは、一般的な種類に名前を付け、ホム関手と同型の関手を選び出します。よく知られている構造の多くはこの 2 番目の種類です。

## プレシーブ

::: definition def:yon-presheaf (プレシーフ)
$\mathcal{C}$ をカテゴリとします。 $\mathcal{C}$ の **presheaf** は関手 $F \colon \mathcal{C}^{\mathrm{op}} \to \mathsf{Set}$ です。プレシーブの射は自然な変換です。小さなカテゴリ $\mathcal{C}$ の場合、$\mathcal{C}$ のプレシーブは関手 カテゴリ $[\mathcal{C}^{\mathrm{op}}, \mathsf{Set}]$ (@def:fnt-functor-category) を形成します。
:::

::: lean def:yon-presheaf
:::

したがって、プレシーフは各オブジェクト $X$ にセット $F(X)$ を与え、各 $f \colon Y \to X$ に逆方向のマップ $F(f) \colon F(X) \to F(Y)$ ($F(1_X) = 1_{F(X)}$ と $F(g \circ f) = F(f) \circ F(g)$) を与えます。 $F(X)$ の要素は、$X$ における $F$ の要素です。自然な変換 $\alpha \colon F \Rightarrow G$ には、各 $X$ のマップ $\alpha_X \colon F(X) \to G(X)$ があり、$f \colon Y \to X$ のその正方形は $\alpha_Y \circ F(f) = G(f) \circ \alpha_X$ となります。 $F$ から $G$ への自然変換のクラスとして $\operatorname{Nat}(F, G)$ と書きます。 $\mathcal{C}$が小さい場合のセットです。

::: example ex:yon-presheaves (プレシーブ)
1. *ホム関数。* 局所的に小さいカテゴリの各オブジェクト $X$ について、$\operatorname{Hom}(-, X)$ は $\operatorname{Hom}(f, X) \colon h \mapsto h \circ f$ (@def:fnt-hom-functors) を持つプレシーフです。
2. *部分集合と開集合。* 反変累乗集合関手 $\mathcal{P} \colon \mathsf{Set}^{\mathrm{op}} \to \mathsf{Set}$ は、$f$ を $T \mapsto f^{-1}(T)$ (@ex:fnt-contravariant) に送信します。同様に、空間 $X$ の開集合の集合である $X \mapsto \mathcal{T}_X$ は、連続写像の下での開集合の逆像が開いているため、$\mathsf{Top}$ 上のプレシーフ $\mathcal{T}$ になります。デュアルスペース $V \mapsto V^{*}$ は、セットとして $\mathsf{Vect}_K$ のプレシーフです。
3. *正しいアクション。* $\mathsf{B}G$ のプリシーフは、$F(g h) = F(h) \circ F(g)$ のようなマップ $F(g)$ を持つセット $X = F(\ast)$ です。 $x \cdot g = F(g)(x)$ の場合、これは $x \cdot (g h) = (x \cdot g) \cdot h$ および $x \cdot 1 = x$ を読み取り、$X$ に対する $G$ の正しいアクションになります。プレシーフ $\operatorname{Hom}(-, \ast)$ は、正しい乗算 $h \cdot g = h g$ によってそれ自体に作用する $G$ です。
4. *グラフ。* $u, v \colon 0 \to 1$ を含む @ex:cat-finite の並列ペアのプリシーフは、2 つのセット $F(0)$ および $F(1)$ と 2 つのマップ $F(u), F(v) \colon F(1) \to F(0)$ です。 $F(0)$ を頂点と呼び、$F(1)$ をエッジと呼びます。エッジ $e$ は、頂点 $F(u)(e)$ から頂点 $F(v)(e)$ まで続きます。したがって、プレシーフは有向グラフであり、2 つの頂点間のループといくつかのエッジが許可されます。プレシーブの射は、頂点のマップと各エッジの端を保持するエッジのマップです。
5. *制限事項* $X$ をスペースとし、その開集合を包含によって順序付けします。プレシーフ $U \mapsto C(U, \mathbb{R})$ は、関数 $C(U, \mathbb{R}) \to C(V, \mathbb{R})$ の制限に $V \subseteq U$ を送信します。プレシーフという名前は、第 12 章で研究されているこの事例に由来しています。
:::

## 代表可能な関手

::: definition def:yon-representable (表現可能な関手)
$\mathcal{C}$ を局所的に小さいカテゴリとします。 $\mathcal{C}$ 上のプレシーフ $F$ は、オブジェクト $A$ と自然同型 $\alpha \colon \operatorname{Hom}(-, A) \Rightarrow F$ が存在する場合、**表現可能**です。 $(A, \alpha)$ のペアは $F$ を表し、$A$ は $F$ を表します。同様に、関手 $G \colon \mathcal{C} \to \mathsf{Set}$ は、オブジェクト $A$ の $\operatorname{Hom}(A, -)$ と自然に同型である場合に表現可能です。
:::

::: lean def:yon-representable
:::

ホム関手は $\alpha$ を単位として表現可能です。最初の興味深い例は冪集合です。

::: proposition prop:yon-power-set (パワーセットは表現可能です)
反変累乗集合関手 $\mathcal{P} \colon \mathsf{Set}^{\mathrm{op}} \to \mathsf{Set}$ は $\{0, 1\}$ で表されます。マップ $\alpha_X \colon \operatorname{Hom}(X, \{0, 1\}) \to \mathcal{P}(X)$、$\chi \mapsto \chi^{-1}(1)$ は自然な同型写像を形成します。
:::

::: proof
各 $\alpha_X$ は全単射です。その逆は、サブセット $S$ をインジケーター関数に送信します。これは、$S$ の $1$ と、$S$ の $0$ です。自然さを求めるなら、$f \colon Y \to X$ と $\chi \colon X \to \{0, 1\}$ とします。それから
$$ \alpha_Y(\chi \circ f) = (\chi \circ f)^{-1}(1) = f^{-1}(\chi^{-1}(1)) = \mathcal{P}(f)(\alpha_X(\chi)) . $$
したがって、$f$ の 2 乗は可換であり、$\alpha$ は自然同型写像 (@def:fnt-natural-iso) です。
:::

::: lean prop:yon-power-set
:::

@fig:yon-representable は、3 つの要素を含むセットの全単射を描画します。同じ証明が空間でも機能しますが、変更が 1 つあります。2 点セットには、$\chi^{-1}(1)$ が開いているときに $\chi$ が連続であるトポロジが必要です。シェルピンスキー空間 $S = \{0, 1\}$ と、オープン セット $\varnothing$、$\{1\}$、および $S$ (G1、@ex:tsp-five) がこの空間です。

::: figure fig:yon-representable {fig=f6-yon-representable width=0.85}
$X = \{1, 2, 3\}$ に対する @prop:yon-power-set の全単射。左: $X$ の 8 つのサブセット (包含順)。右: 8 つのマップ $\chi \colon X \to \{0, 1\}$ は、それぞれサブセット $\chi^{-1}(1)$ の場所に単語 $\chi(1)\chi(2)\chi(3)$ として書き込まれます。プログラムは、$\chi \mapsto \chi^{-1}(1)$ が全単射であること、およびそれが自然であることをチェックします。つまり、最大 3 つの要素を持つセット間のすべてのマップ $f$、$(\chi \circ f)^{-1}(1) = f^{-1}(\chi^{-1}(1))$ についてです。
:::

::: proposition prop:yon-sierpinski (オープンセットはシェルピンスキー空間へのマップです)
$\mathsf{Top}$ 上の開集合のプレシーフ $\mathcal{T}$ は、シェルピンスキー空間 $S$ で表されます。マップ $\operatorname{Hom}(X, S) \to \mathcal{T}_X$、$\chi \mapsto \chi^{-1}(1)$ は自然な同型写像を形成します。
:::

::: proof
$\chi \colon X \to S$ を任意のマップとします。開いた集合 $\varnothing$ および $S$ の逆イメージは、開いた $\varnothing$ および $X$ です。したがって、$\chi$ は、$\chi^{-1}(1)$ が開いているときとまったく連続しています。したがって、$\chi \mapsto \chi^{-1}(1)$ は、連続マップ $X \to S$ から $X$ の開集合への全単射であり、その逆関数として $U$ の指標関数が使用されます。自然性は @prop:yon-power-set の証明における計算です。
:::

::: lean prop:yon-sierpinski
:::

@fig:yon-sierpinski は、3 つの点とその開集合の 1 つを持つ空間を $S$ へのマップとして表示します。

::: figure fig:yon-sierpinski {fig=f6-yon-sierpinski width=0.8}
左: ネストされたボックスとして描画されたオープン セット $\varnothing$、$\{a\}$、$\{a, b\}$、および $X$ を含む空間 $X = \{a, b, c\}$。右: シェルピンスキー空間 $S$ と、その 1 つのオープン ポイント $1$ 。オープン セット $U = \{a, b\}$ は、アクセント カラーの $\chi_U(a) = \chi_U(b) = 1$ および $\chi_U(c) = 0$ を含むマップ $\chi_U$ です。プログラムは、3 つの要素を含むセット上の $29$ トポロジをリストし、連続マップが $S$ にマッピングされ、開いたセットが $\chi \mapsto \chi^{-1}(1)$ によって一致することをそれぞれチェックします。
:::

表現可能な関手は、共変関手の間でもプレシーブ間でも同様に一般的です。次の例では、項目 1 ～ 3 は共変関手であり、項目 4 は presheaf です。

::: example ex:yon-representable (代表可能な関手)
1. *グループ。* 忘却関手 $U \colon \mathsf{Grp} \to \mathsf{Set}$ は $\mathbb{Z}$ で表されます。準同型写像 $\varphi$ は $\varphi(1)$ によって決定され、各 $g \in G$ は $n \mapsto g^n$ を与えるため、マップ $\operatorname{Hom}(\mathbb{Z}, G) \to U(G)$、$\varphi \mapsto \varphi(1)$ は全単射です。それぞれの準同型 $\psi \colon G \to G'$ は $\psi(\varphi(1)) = (\psi \circ \varphi)(1)$ なので当然です。
2. *リング。* 忘れっぽい関手 $\mathsf{CRing} \to \mathsf{Set}$ は、$\mathbb{Z}[x]$、$\varphi \mapsto \varphi(x)$ で表されます。可換環 $R$ の場合、準同型 $\mathbb{Z} \to R$ が 1 つだけあり、A4 @prop:pring-universal は、それを $r \in R$ ごとに $x \mapsto r$ との準同型まで正確に 1 つの方法で拡張します。
3. *スペース。* 忘却関手 $\mathsf{Top} \to \mathsf{Set}$ は、空間 $\{\ast\}$ と 1 点の $f \mapsto f(\ast)$ で表されます。 1 つの点を持つ空間からのすべてのマップは連続しています。
4. *線形形式。* $V$ 上の線形形式は線形マップ $V \to K$ であるため、$\mathsf{Vect}_K$ 上の集合の前層としての双対空間は $\operatorname{Hom}(-, K)$ です。したがって、$K$ はそれを表し、$\alpha$ がアイデンティティになります。
:::

次の例では、2 つの変数の多項式リングの商が必要です。 $\mathbb{Z}[x, x^{-1}]$ をリング $\mathbb{Z}[x, y]/(xy - 1)$ とし、$y$ のクラスは $x$ のクラスの逆です。

::: proposition prop:yon-ring-units (単位は表現可能です)
リング $R$ をユニットの集合 $R^{\times}$ (A4、@def:rng-unit) に送信する関手 $\mathsf{CRing} \to \mathsf{Set}$ と、その制限への準同型射影は、$\mathbb{Z}[x, x^{-1}]$ で表されます。全単射は $\varphi$ を $\varphi(x)$ に送信します。
:::

::: proof
準同型は $1$ を維持するため、逆 $b$ を持つユニット $a$ を、逆 $\varphi(b)$ を持つユニット $\varphi(a)$ にマップします。したがって、関手は明確に定義されています。 A4、@prop:rquo-universalにより、準同型$\mathbb{Z}[x, y]/(xy - 1) \to R$は、カーネルに$xy - 1$が含まれる準同型$\Phi \colon \mathbb{Z}[x, y] \to R$と同じです。 A4 の @prop:pring-universal を $\mathbb{Z}[x]$ に適用し、次に $\mathbb{Z}[x][y]$ に適用すると、このような $\Phi$ は、$R$ と $ab = 1$ のペア $(a, b) = (\Phi(x), \Phi(y))$ と同じになります。単位には逆数が 1 つだけあるため、これらのペアは単位 $a$ または $R$ と一致します。準同型 $R \to R'$ は両側で同じように $a$ に作用するため、全単射は自然です。
:::

::: lean prop:yon-ring-units
:::

各例では、表現は 1 つの要素によって決定されます。 $\mathcal{P}$ の場合、それは $\{0, 1\}$ のサブセット $\{1\}$、アイデンティティ マップのイメージです。グループの $U$ の場合は $1 \in \mathbb{Z}$、ユニットの場合は $x$ です。次のセクションの米田補題は、これが常に起こることを示しています。

::: check chk:yon-representable
1. $\mathsf{Set}$ 上のプレシーフ $X \mapsto \mathcal{P}(X) \times \mathcal{P}(X)$ が 4 つの要素の集合で表されることを示します。
2. 平行ペアのプレシーフのグラフで、$\operatorname{Hom}(-, 0)$ と $\operatorname{Hom}(-, 1)$ の頂点とエッジは何ですか?
3. $\{0, 1\}$ のどのサブセットが、@prop:yon-power-set の下の $\{0, 1\}$ のアイデンティティ マップに対応しますか? $S$ のどのオープン セットが、@prop:yon-sierpinski の下の $S$ の恒等マップに対応しますか?
:::
