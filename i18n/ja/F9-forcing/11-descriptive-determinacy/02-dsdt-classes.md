---
title: 実数の集合のクラス
---

実数のセットを定義するために必要なものによって並べ替えます。このセクションでは、可算選択付きの ZF (@sec:cho-weak-forms) を使用します。

## スペース

すべての自然数列 (@def:cplt-baire-sequence-space) の空間 $\mathcal{N} = \omega^\omega$ と、ビット列のその閉部分集合 $\mathcal{C} = 2^\omega$、*カントール空間* を使用します。 $\mathcal{N}$ の要素をこの章では *real* と呼びます。自然数の有限列の集合は $\omega^{<\omega}$ です。 $s \in \omega^{<\omega}$ の長さは $\operatorname{len}(s)$、$s$ の後に $t$ が続くシーケンスは $s^\frown t$、$x \restriction n$ は $x$ の最初の $n$ 項のシーケンスです。 $s \in \omega^{<\omega}$の場合は

$$ [s] = \{x \in \mathcal{N} : s \subseteq x\} , $$

$s$ で始まるすべての $x$ のセット。これらのセットは基本的なオープン セットです。 $[s]$ の補数は他の基本的な開いたセットの和集合であるため、各 $[s]$ も閉じています。

@thm:cplt-nn-irrationals により、空間 $\mathcal{N}$ は $(0, 1)$ の無理数と同相です。したがって、可算集合までは線について話します。 $\mathcal{N}^k$という商品も使用しております。これらは $\mathcal{N}$ と同型です。2 つのシーケンス $x$ と $y$ を 1 つのシーケンス $x_0, y_0, x_1, y_1, \dots$ として記述します。自然数 $m$ は、数列 $(m, 0, 0, \dots)$ としてカウントされます。次の $X$ は、これらのスペースの 1 つです。

## ボーレルセット

開集合から始めて、可算和集合と補集合を許可します。これによりレベルが得られます。

::: definition def:dsdt-borel (ボレル階層)
$1 \le \alpha < \omega_1$ の場合、$X$ のサブセットのクラス $\boldsymbol{\Sigma}^0_\alpha$、$\boldsymbol{\Pi}^0_\alpha$、および $\boldsymbol{\Delta}^0_\alpha$ が再帰によって定義されます。

- セットが開いている場合は $\boldsymbol{\Sigma}^0_1$ です。
- 補数が $\boldsymbol{\Sigma}^0_\alpha$ の場合、セットは $\boldsymbol{\Pi}^0_\alpha$ です。
- $\alpha > 1$ の場合、集合が和集合 $\bigcup_{i \in \omega} A_i$ の場合は $\boldsymbol{\Sigma}^0_\alpha$ であり、一部の $\beta_i < \alpha$ では各 $A_i$ が $\boldsymbol{\Pi}^0_{\beta_i}$ になります。
- $\boldsymbol{\Sigma}^0_\alpha$ と $\boldsymbol{\Pi}^0_\alpha$ の両方である場合、セットは $\boldsymbol{\Delta}^0_\alpha$ です。

これは **Borel 階層**であり、そのメンバーは $X$ の *Borel セット* です。
:::

したがって、$\boldsymbol{\Pi}^0_1$ セットは閉じられます。 $\boldsymbol{\Sigma}^0_2$ セットは閉セットの可算和集合であり、$\boldsymbol{\Pi}^0_2$ セットは開セットの可算交差です。 $\beta < \alpha$ の場合、各 $\boldsymbol{\Sigma}^0_\beta$ または $\boldsymbol{\Pi}^0_\beta$ セットは $\boldsymbol{\Delta}^0_\alpha$ になります。 $\beta = 1$ の場合、各開集合は $[s]$ の閉集合の可算和集合であるため、これは当てはまります。

Borel セットは可算和集合と補数の下で閉じられるため、ステップ $\omega_1$ では新しいセットは発生しません。たとえば、$A_i$ のレベルが $\alpha_i$ であるとします。可算選択により、$\omega_1$ は正規であるため、$\alpha = \sup_i (\alpha_i + 1)$ は可算であり、$\bigcup_i A_i$ は最大でも $\alpha$ のレベルになります。連続プリイメージはレベルを維持します。$f : X \to Y$ が連続で、$B \subseteq Y$ が $\boldsymbol{\Sigma}^0_\alpha$ である場合、帰納法により、$f^{-1}(B)$ は $\boldsymbol{\Sigma}^0_\alpha$ になります。 @fig:dsdt-hierarchy はレベルを示します。

::: example ex:dsdt-infinitely-many (無限にたくさんある)
$P \subseteq \mathcal{C}$ を無限に多くの 1 を持つシーケンスのセットとする。したがって、各 $n$ には、$x_m = 1$ を含む $m > n$ があり、
$$ P = \bigcap_{n \in \omega} \ \bigcup_{m > n} \{x \in \mathcal{C} : x_m = 1\} . $$ {#eq:dsdt-無限に多}
中央のセットはオープンなので、$P$ は $\boldsymbol{\Pi}^0_2$ です。 $\boldsymbol{\Sigma}^0_2$ではありません。 $P = \bigcup_i F_i$ と閉じた $F_i$ があるとします。 $P$ の補数は可算であるため、1 つの点を持つ可算多くの閉集合の和集合です。これらの閉じたセットを合わせると、$\mathcal{C}$ がカバーされます。 $P$ とその補数の両方が各 $[s]$ を満たすため、それぞれの内部は空です。これは、ベア圏定理 (@thm:baire-category) に矛盾します。
:::

::: figure fig:dsdt-hierarchy {fig=f9-dsdt-hierarchy width=0.98}
授業。各クラスは、その右側のすべてのクラスに含まれます。 Borel セットには $\omega_1$ レベルがあります。それらの後には射影クラスが続きます。
:::

セット $U \subseteq \mathcal{N} \times X$ には *セクション* $U_a = \{x \in X : (a, x) \in U\}$ があります。 $U$ が $\Gamma$ 内にあり、そのセクションが $\Gamma$ 内にある $X$ のサブセットである場合、セットのクラス $\Gamma$ にとって *普遍的* です。このようなセットは、レベルが異なることを示しています。

$a \in \mathcal{N}$ の場合、$(a)_i$ を実際の $m \mapsto a(\langle i, m \rangle)$ とします。ここで、$\langle i, m \rangle$ は計算可能なペアの番号です。したがって、1 つの実数 $a$ は実数 $(a)_0, (a)_1, \dots$ のシーケンスをコード化します。

::: proposition prop:dsdt-borel-strict (レベルが違います)
$1 \le \alpha < \omega_1$ の場合、$\boldsymbol{\Sigma}^0_\alpha$ のユニバーサル セットがあり、実数の $\boldsymbol{\Sigma}^0_\alpha$ セットの一部は $\boldsymbol{\Pi}^0_\alpha$ ではありません。
:::

::: proof
*ユニバーサルセット。* $X = \mathcal{N}$ とし、$s_0, s_1, \dots$ を $\omega^{<\omega}$ のリストとします。 $\alpha = 1$ の場合、$a(i) = 1$ および $s_i \subseteq x$ を含む $i$ がある場合は、$(a, x) \in U^1$ にします。 $\alpha > 1$ とし、$\beta_0, \beta_1, \dots$ を、各 $\beta$ が無限に頻繁に出現する $1 \le \beta < \alpha$ を含む順序数 $\beta$ のリストとする。 $((a)_i, x) \notin U^{\beta_i}$の$i$がある場合は$(a, x) \in U^\alpha$とします。マップ $(a, x) \mapsto ((a)_i, x)$ は連続しているため、$U^\alpha$ は $\boldsymbol{\Sigma}^0_\alpha$ になります。レベル $\boldsymbol{\Pi}^0_{\gamma_j}$ のセット $A_j$ の各和集合はセクションです。異なる $j$ については、$\beta_i = \gamma_j$ を持つ異なる $i$ を取り、$(a)_i$ として $A_j$ の補数のコードを取得します。もう一方の $i$ については、$(a)_i$ を空間全体のコードとします。

*対角線*を$D = \{x : (x, x) \in U^\alpha\}$とします。連続プリ画像としては$\boldsymbol{\Sigma}^0_\alpha$です。 $D$ の補数が $\boldsymbol{\Sigma}^0_\alpha$ の場合、セクション $U^\alpha_a$ になります。すると$a \in D \iff (a, a) \in U^\alpha \iff a \notin D$、矛盾。
:::

## 予測

ルベーグは 1905 年に、平面内のボレル集合の線への射影はボレル集合 [@lebesgue1905] であると書きました。これは誤りです。投影は新しいクラス (@fig:dsdt-analytic) を形成します。

::: definition def:dsdt-projective (解析セットと射影セット)
セット $A \subseteq X$ は **分析セット**、または $\boldsymbol{\Sigma}^1_1$ (閉セット $F \subseteq X \times \mathcal{N}$ がある場合)
$$ x \in A \quad \Longleftrightarrow \quad \text{there is a } y \in \mathcal{N} \text{ with } (x, y) \in F . $$ {#eq:dsdt-projection}
$n \ge 1$ の場合、その補数が $\boldsymbol{\Sigma}^1_n$ の場合、セットは $\boldsymbol{\Pi}^1_n$ になります。セット $A \subseteq X$ は、$\boldsymbol{\Pi}^1_n$ セット $B \subseteq X \times \mathcal{N}$ の投影である場合、$\boldsymbol{\Sigma}^1_{n + 1}$ となるため、ある $y$ の $(x, y) \in B$ であれば、正確に $x \in A$ になります。 $\boldsymbol{\Sigma}^1_n$と$\boldsymbol{\Pi}^1_n$の場合、セットは$\boldsymbol{\Delta}^1_n$となります。一部の $n$ に対して $\boldsymbol{\Sigma}^1_n$ である集合は **射影集合** です。 $\boldsymbol{\Pi}^1_1$ セットは *coanalytic* と呼ばれます。 (これらの単語は分析機能とは関係ありません。)
:::

::: figure fig:dsdt-analytic {fig=f9-dsdt-analytic width=0.8}
分析セット $A$ は、閉じたセット $F$ のシャドウです。点 $x$ は、その上の線が $F$ と交わる場合、$A$ 内にあります。この行のポイント $y$ が証人です。点 $x'$ は、その行全体が $F$ に欠けている場合、$A$ には含まれません。
:::

紙の上の絵はここで誤解を招く可能性があります。平面内に設定された閉じた *境界のある* 影は閉じています。しかし、$\mathcal{N}$はコンパクトではありません。

多くの本では、分析セットはポーランド空間の連続画像です。これも同じです。 $A$ が空ではなく、連続 $f$ の $A = f(\mathcal{N})$ の場合、$f$ のグラフは閉じられ、$A$ はその投影になります。空ではないポーランド空間は $\mathcal{N}$ (@thm:cplt-polish-image) の連続イメージであり、@eq:dsdt-projection 内の閉集合 $F$ はポーランド空間です。

## 機械が書けるコード

集合論のモデルに関する質問については、定義でどの *パラメータ* が使用されているかを知る必要があります。セット $Z$ の *ツリー* は、各メンバーの各初期セグメントを含む $Z$ の要素の有限シーケンスのセットです。ツリー $T$ の *分岐* は、すべての $n$ に対して $z \restriction n \in T$ を含む無限シーケンス $z$ であり、$[T]$ は分岐のセットです。ペアの有限シーケンスを、同じ長さのシーケンスのペア $(s, t)$ として書きます。つまり、$\omega \times \omega$上のツリー$T$の場合

$$ [T] = \{(x, y) \in \mathcal{N}^2 : (x \restriction n, y \restriction n) \in T \text{ for all } n\} . $$ {#eq:dsdt-ブランチ}

セット $[T]$ は閉じられています。各閉集合 $F \subseteq \mathcal{N}^2$ は次の形式になります。ここで、$T$ は、$(x, y) \in F$ を含むすべての $(x \restriction n, y \restriction n)$ の集合です。 $\mathcal{N}^k$ のサブセットについては、同様に $\omega^k$ 上のツリーを使用します。

$a \in \mathcal{N}$ にしましょう。数値と有限数列の関係は、それを決定するプログラムがあれば*$a$から決定可能*です。プログラムは値 $a(i)$ を要求することができ、有限ステップを経た後、各入力で停止します。

::: definition def:dsdt-lightface (パラメータを持つクラス)
$a \in \mathcal{N}$ にしましょう。集合 $A \subseteq \mathcal{N}^k$ は、$a$ から決定可能な $\omega^k \times \omega$ 上のツリー $T$ に対する $[T]$ の投影である場合、$\Sigma^1_1(a)$ になります。クラス $\Pi^1_n(a)$、$\Sigma^1_{n + 1}(a)$、および $\Delta^1_n(a)$ は、@def:dsdt-projective と同様に補数と射影によってそこから派生します。 $a = (0, 0, 0, \dots)$の場合は、$\Sigma^1_n$、$\Pi^1_n$、$\Delta^1_n$と書きます。これらの細い文字は **lightface クラス**の名前で、太い文字のクラスは *太字*です。
:::

実数はその要素をリストできるため、$\omega \times \omega$ 上の各ツリーはいくつかの $a$ から決定可能です。したがって、一部の $a$ が $\Sigma^1_n(a)$ である場合、セットは正確に $\boldsymbol{\Sigma}^1_n$ になります。ただし、プログラムは可算数しかないため、$\Sigma^1_n$ になるセットは可算数だけです。

実数 $x, y, \dots$ に関するステートメントは、$x, y, \dots$ と $a$ の値を持つプログラムが「and」、「or」、「not」、および自然数に対する量化子によって決定する関係からそれを取得する場合、*$a$ の算術* になります。 @ex:dsdt-infinitely-many の定義は 1 つです。$n$ ごとに、$x_m = 1$ を持つ $m > n$ があります。

::: proposition prop:dsdt-closure (授業のルール)
$a \in \mathcal{N}$ と $n \ge 1$ とします。

1. $a$ で算術的な各集合は $\Delta^1_1(a)$ です。
2. $\Sigma^1_n(a)$ と $\Pi^1_n(a)$ は、有限和集合と共通部分、および量化子「すべての $m \in \omega$ がある」および「すべての $m \in \omega$ に対して」の下で閉じられます。
3. $\Sigma^1_n(a)$ は「$y \in \mathcal{N}$ あり」で閉じられ、$\Pi^1_n(a)$ は「すべての $y \in \mathcal{N}$ で」で閉じられます。
4. $A$ がこれらのクラスのいずれかにあり、プログラムが $x$ と $a$ の値から $f(x)$ の値を計算する場合、$f^{-1}(A)$ は同じクラスに属します。
5. $\Sigma^1_n(a)$ と $\Pi^1_n(a)$ のセットは $\Delta^1_{n + 1}(a)$ です。

ルールは太字のクラスにも当てはまります。 $f$ は任意の連続マップにすることができ、可算結合や交差は $\boldsymbol{\Sigma}^1_n$ および $\boldsymbol{\Pi}^1_n$ から導き出されません。したがって、各 Borel セットは $\boldsymbol{\Delta}^1_1$ です。
:::

::: proof
*正規形* $R$ という関係がある場合、集合 $A$ は正確に $\Sigma^1_1(a)$ になります。
$$ x \in A \iff \exists y \, \forall k \ R(x, y, k) , $$ {#eq:dsdt-normal-form}
ここで、プログラムは、$k$ と $x$、$y$、$a$ の値から $R(x, y, k)$ を決定します。各ツリーはそのような $R$ を与えます。逆に、同じ長さのシーケンスのペア $(s, t)$ $n$ に対して、各 $k < n$ および最大 $n$ ステップでプログラムを実行します。 $s$ および $t$ 以外の用語を要求する場合は停止します。 $T$ を、決して「いいえ」と言わないペアのセットとする。すると、$T$ は $a$ から決定可能な木になります。 $(x, y)$ のペアは、$R(x, y, k)$ がすべての $k$ に対して成立する場合に正確に分岐します。これは、有限多くのステップの後に「いいえ」が来るためです。

*$n = 1$ の場合。* 数量詞を組み合わせます。 「$m$がある」場合は、$y$の前に$m$を書きます。 「$z$ がある」場合は、$y$ と $z$ を 1 つの実数でコーディングします。 「すべての$m$用」には使用します
$$ \forall m \, \exists y \, \forall k \ R(x, m, y, k) \iff \exists z \, \forall m \, \forall k \ R(x, m, (z)_m, k) , $$ {#eq:dsdt-スコレム}
ここで、可算選択は各 $m$ の $y$ を選択し、ペア $(m, k)$ のコードは 2 の 1 つの量化子を作成します。 (ルール 1 については、選択は必要ありません。$y$ は自然数であり、最小のものを採用します。) 「または」と「および」は、$m \in \{0, 1\}$ に対する量化子です。計算可能な $f(x)$ を $R$ に入れても、プログラムがそれを決定します。したがって、ルール 2 ～ 4 は $\Sigma^1_1(a)$ に当てはまり、補足により $\Pi^1_1(a)$ にも当てはまります。プログラムが決定する関係は両方のクラスに含まれるため、ルール 2 では各算術セットが含まれます。

*$n$ から $n + 1$ へのステップ。* $\Sigma^1_{n + 1}(a)$ セットは、$\Pi^1_n(a)$ に $B$ を含む $\exists y \, B(x, y)$ の形式を持ち、$\Pi^1_n(a)$ がルールを満たします。同じ公式が $\Sigma^1_{n + 1}(a)$ についても証明します。

*ルール 5.* 出現しない実数に量化子を追加できます。したがって、各 $\Sigma^1_n(a)$ セットは $\Pi^1_{n + 1}(a)$ であり、各 $\Pi^1_n(a)$ セットは $\Sigma^1_{n + 1}(a)$ です。集合 $\forall k \, R$ は算術演算なので、$\Pi^1_1(a)$ になります。したがって、$\exists y \, \forall k \, R$ は $\Sigma^1_2(a)$ となり、残りは補数と射影による帰納法によって続きます。

*太字。* 連続マップは、いくつかの $a$ から計算できます。実数では、$(s, t)$ と $f([s]) \subseteq [t]$ のペアをリストできます。各 $m$ の $A_m$ を $\Sigma^1_n(a_m)$ とします。 1 つの実際の $a$ は、すべての $a_m$ とプログラムの番号をコード化します。この場合、$\{(m, x) : x \in A_m\}$ は $\Sigma^1_n(a)$ となり、ルール 2 が適用されます。 $y$ を使用しない @eq:dsdt-normal-form の場合、開集合と閉集合は解析的であるため、すべての Borel 集合は解析的です。それらの補語は Borel であるため、分析的でもあります。
:::

## Borel ではない分析セット

::: theorem thm:dsdt-analytic-not-borel (サスリン)
分析セットに共通の $\Sigma^1_1$ セット $U \subseteq \mathcal{N} \times \mathcal{N}$ があります。セット $D = \{x : (x, x) \in U\}$ は分析的ですが、共分析的ではありません。したがって、ボレルセットではありません。
:::

::: proof
$(s, t) \mapsto \langle s, t \rangle$ を、同じ長さの有限シーケンスのペアの計算可能な番号付けとします。 $a \in \mathcal{N}$ の場合、$T_a$ をすべての $i \le \operatorname{len}(s)$ に対する $(s, t)$ と $a(\langle s \restriction i, t \restriction i \rangle) = 0$ のペアのセットとします。各 $T_a$ はツリーであり、一部の $a$ では各ツリーが $T_a$ になります。しましょう
$$ U = \{(a, x) : \exists y \, \forall i \ a(\langle x \restriction i, y \restriction i \rangle) = 0\} . $$ {#eq:dsdt-universal}
これは @eq:dsdt-normal-form の形式なので、$U$ は $\Sigma^1_1$ になります。そのセクションは、セット $[T_a]$ の投影です。これらはすべて実数の分析セットです。

ルール 4 により、セット $D$ は分析的です。その補数が分析的であると仮定します。次に、セクション $U_a$ であり、
$$ a \in D \iff (a, a) \in U \iff a \in U_a \iff a \notin D , $$ {#eq:dsdt-diagonal}
矛盾です。 Borel セットを補うものは Borel であり、非常に分析的です。したがって、$D$ は Borel セットではありません。
:::

同じ証明が各レベルで機能します。 $V$ が $\mathcal{N}^2$ の $\boldsymbol{\Sigma}^1_n$ サブセットに対してユニバーサルである場合、一部の $y$ に対する $(a, x, y) \notin V$ を含む $(a, x)$ のセットは、$\boldsymbol{\Sigma}^1_{n + 1}$ に対してユニバーサルです。したがって、射影階層には各レベルに新しいセットがあります。

::: check chk:dsdt-classes
1. 各数値が最大でも有限の頻度で出現する $x \in \mathcal{N}$ のセットの定義はどのレベルに相当しますか?
2. なぜ実数の可算集合は $\boldsymbol{\Sigma}^0_2$ なのでしょうか?
3. $y$ が $x$ の並べ替えであるようなペア $(x, y)$ のセット: 実数に対する 1 つの量化子で記述します。なしでも書けますか？
4. @thm:dsdt-analytic-not-borel の証明で、補数の代わりに $D$ 自体の矛盾が得られないのはなぜですか?
:::
