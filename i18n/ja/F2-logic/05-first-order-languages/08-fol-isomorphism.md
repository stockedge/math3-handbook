---
title: 部分構造、同型写像、および接頭構造
---

このセクションでは構造を比較します。部分構造は、その関数の下で閉じられた構造の一部であり、量化子のない式を保持します。同型写像は要素の名前を変更したもので、すべての式が保持されます。セクションの最後の部分では、各式をすべての量化子を先頭にした形式にまとめます。これは、後の章で式の複雑さを測定するために使用されます。

## 基礎構造

::: definition def:fol-substructure (下部構造)
$\mathfrak{A}$ と $\mathfrak{B}$ を $\mathcal{L}$ 構造とします。次に、$\mathfrak{A}$ は、$A \subseteq B$ の場合、$\mathfrak{B}$ の **サブ構造** であり、$\mathfrak{A} \subseteq \mathfrak{B}$ と書かれます。

1. 各定数シンボル $c$ の $c^{\mathfrak{A}} = c^{\mathfrak{B}}$。
2. 各 $n$ 項関数シンボル $f$ およびすべての $a_1, \dots, a_n \in A$ の $f^{\mathfrak{A}}(a_1, \dots, a_n) = f^{\mathfrak{B}}(a_1, \dots, a_n)$。
3. 各 $n$ 項の関係記号 $R$ に対する $R^{\mathfrak{A}} = R^{\mathfrak{B}} \cap A^n$。
:::

::: lean def:fol-substructure
:::

したがって、部分構造はそのユニバースによって与えられます。つまり、各 $c^{\mathfrak{B}}$ を含み、各 $f^{\mathfrak{B}}$ の下で閉じられる空ではない [[サブセット]] $A \subseteq B$ です。関係は $A$ まで削減されます。関係記号のみを含む言語の場合、空でない各サブセットは部分構造の世界です。

::: example ex:fol-substructures (基礎構造)
1. $(\mathbb{Z}, <) \subseteq (\mathbb{Q}, <) \subseteq (\mathbb{R}, <)$、および順序を持つ空でない有理数の各セットは、$(\mathbb{Q}, <)$ の部分構造です。
2. 言語 $\{0, +\}$ では、偶数の整数が $(\mathbb{Z}, 0, +)$ の部分構造を形成します。言語 $\{0, 1, +, \cdot\}$ では、$1$ は偶数ではないため、そうではありません。
3. @fig:fol-structure-tables の構造 $\mathfrak{A}$ では、部分構造に $c^{\mathfrak{A}} = 0$ が含まれており、$f^{\mathfrak{A}}$ の下で閉じられているため、$0$、$1$、$2$、$3$ が含まれています。 $\mathfrak{A}$ の唯一の下部構造は $\mathfrak{A}$ 自体です。
:::

::: proposition prop:fol-substructure-qf (部分構造は量指定子のない式を保持します)
$\mathfrak{A} \subseteq \mathfrak{B}$、$\varphi$ を量化子のない式、$s$ を $\mathfrak{A}$ の代入とします。次に、$\mathfrak{B} \models \varphi[s]$ の場合に限り、$\mathfrak{A} \models \varphi[s]$ になります。
:::

::: proof
$A \subseteq B$ 以降、$\mathfrak{A}$ の割り当ては、$\mathfrak{B}$ の割り当てでもあります。項の帰納法により、各項 $t$ の $t^{\mathfrak{A}}[s] = t^{\mathfrak{B}}[s]$: これは、節 1 によって変数と定数シンボルに当てはまり、節 2 によって関数記号を通過します。原子式 $R(t_1, \dots, t_n)$ の場合、値のタプルは $A^n$ にあり、節 3 によって、それが $R^{\mathfrak{B}}$ にあるときは正確に $R^{\mathfrak{A}}$ になります。方程式と$\bot$は両方とも同じです。接続詞の後に帰納法が続きます。
:::

::: lean prop:fol-substructure-qf
:::

数量子は保持されません。命令 $(\mathbb{Q}, <)$ は密度文を満たします
$$
\delta = \forall x \, \forall y \, (x < y \to \exists z \, (x < z \wedge z < y)) ,
$$
$0$ と $1$ の間に整数はありません。 $\mathbb{Q}$ の証人 $z = 1/2$ は下部構造内にありません。ただし、$\theta$ に量化子が含まれていない $\forall x_1 \cdots \forall x_n \, \theta$ 形式の文は、$\mathfrak{B}$ から各部分構造 (@exr:fol-universal-substructure) に渡されます。

## 同型

::: definition def:fol-isomorphism (構造の同型性)
$\mathfrak{A}$ と $\mathfrak{B}$ を $\mathcal{L}$ 構造とします。 $\mathfrak{A}$ から $\mathfrak{B}$ への**同型**は、次のような全単射関数 $h \colon A \to B$ です。

1. 各定数シンボル $c$ の $h(c^{\mathfrak{A}}) = c^{\mathfrak{B}}$。
2. 各 $n$ 項関数シンボル $f$ およびすべての $a_1, \dots, a_n \in A$ の $h(f^{\mathfrak{A}}(a_1, \dots, a_n)) = f^{\mathfrak{B}}(h(a_1), \dots, h(a_n))$。
3. $(h(a_1), \dots, h(a_n)) \in R^{\mathfrak{B}}$ の場合およびその場合に限り、各 $n$ 項関係記号 $R$ およびすべての $a_1, \dots, a_n \in A$ について、$(a_1, \dots, a_n) \in R^{\mathfrak{A}}$。

$\mathfrak{A}$ から $\mathfrak{B}$ への同型がある場合、構造は *同型* であり、$\mathfrak{A} \cong \mathfrak{B}$ と書かれます。
:::

::: lean def:fol-isomorphism
:::

同型は要素の名前を変更し、言語が認識できるすべてのものを保持します。ここでの全単射は @def:bijective の意味で意味されます。同型の逆も同型、2 つの同型の合成も同型なので、$\cong$ は言語の構造上の同値関係となります。マップ $n \mapsto 2n$ は、$(\mathbb{Z}, 0, +)$ から偶数整数の部分構造への同型であるため、構造はそれ自体の適切な部分構造と同型になる可能性があります。 @fig:fol-isomorphism は 2 つのグラフ間の同型を示しています。

::: figure fig:fol-isomorphism {fig=f2-fol-isomorphism width=0.95}
言語 $\{E\}$ の 2 つの構造と、それらの間の同型 $h$。左側は、ユニバース $\{a, b, c, d\}$ を含むグラフ $\mathfrak{G}$ です。右側にはユニバース $\{1, 2, 3, 4\}$ があります。マップ $h$ は $a \mapsto 2$、$b \mapsto 3$、$c \mapsto 1$、および $d \mapsto 4$ を送信し、$\mathfrak{G}$ の各エッジは右側のエッジに進み、右側の各エッジは $\mathfrak{G}$ のエッジから来ます。
:::

::: theorem thm:fol-isomorphism-invariance (同型性により満足感が保たれる)
$h$ を $\mathfrak{A}$ から $\mathfrak{B}$ への同型写像とする。各式 $\varphi$ および $\mathfrak{A}$ の各代入 $s$ について、
$$
\mathfrak{A} \models \varphi[s] \quad \text{if and Only if} \quad \mathfrak{B} \models \varphi[h \circ s] 。
$$
特に、同形構造は同じ文を満たします。
:::

::: proof
まず、$t$ の帰納法により、各項 $t$ の $h(t^{\mathfrak{A}}[s]) = t^{\mathfrak{B}}[h \circ s]$ を計算します。変数の場合は両側が $h(s(x))$ で、定数記号の場合は節 1 を使用し、$f(t_1, \dots, t_n)$ の場合は節 2 と帰納仮説を使用します。ここで、$\varphi$ ですべての $s$ に対して一度に誘導を使用します。

$R(t_1, \dots, t_n)$ の場合、第 3 条と条件に関する事実が主張を与えます。 $t_1 = t_2$ の場合: $h$ は単射であり、これは $t_1^{\mathfrak{B}}[h \circ s] = t_2^{\mathfrak{B}}[h \circ s]$ であるため、$t_1^{\mathfrak{A}}[s] = t_2^{\mathfrak{A}}[s]$ は $h(t_1^{\mathfrak{A}}[s]) = h(t_2^{\mathfrak{A}}[s])$ の場合にのみ成立します。接続詞は帰納仮説から導き出されます。

$\forall x \, \psi$ の場合: $h \circ (s(x \mid a)) = (h \circ s)(x \mid h(a))$ に注意してください。したがって、$\mathfrak{A} \models \forall x \, \psi[s]$ は、各 $a \in A$ について $\mathfrak{A} \models \psi[s(x \mid a)]$ を意味し、帰納仮説により、各 $a \in A$ について $\mathfrak{B} \models \psi[(h \circ s)(x \mid h(a))]$ を意味します。 $h$ は全射的であるため、$a$ が $A$ 上で実行されるとき、$h(a)$ は $B$ 全体上で実行されます。つまり、$b \in B$ ごとに $\mathfrak{B} \models \psi[(h \circ s)(x \mid b)]$、つまり $\mathfrak{B} \models \forall x \, \psi[h \circ s]$ が実行されることを意味します。 $\exists x \, \psi$のケースも同様です。
:::

::: lean thm:fol-isomorphism-invariance
:::

証明では、$h$ の各プロパティを 1 か所で使用します。関係節は関係記号を処理し、単射は $=$ を処理し、全射は量化子を処理します。 Examples/F2/fol のテストでは、式とすべての代入のリストについて、$\{0, 1, 2, 3\}$ の全単射によって移動された構造 $\mathfrak{A}$ の定理をチェックします。

定理は、2 つの構造が同型ではないことを示すための主要なツールです。つまり、一方が true、もう一方が false である文を見つけます。 @fig:fol-zq-orders は、注文に関する 2 つの例を示しています。

::: figure fig:fol-zq-orders {fig=f2-fol-zq-orders width=0.95}
文によって区別される 3 つの命令。 $(\mathbb{N}, <)$ には最小要素があり、$(\mathbb{Z}, <)$ には要素がないため、文 $\exists x \, \forall y \, \neg (y < x)$ によってそれらが分離されます。 $(\mathbb{Z}, <)$ には $0$ と $1$ の間にギャップがあり、$(\mathbb{Q}, <)$ には各間隔にポイントがあるため、密度センテンス $\delta$ によってそれらが分離されます。
:::

したがって、第 10 章 F1 によると、3 つのセットは同じサイズですが、$(\mathbb{N}, <)$、$(\mathbb{Z}, <)$、および $(\mathbb{Q}, <)$ は同型ではありません。定理の逆は失敗します。 $(\mathbb{Q}, <)$ と $(\mathbb{R}, <)$ の順序は同型ではありません。$\mathbb{Q}$ は可算可能ですが、$\mathbb{R}$ は可算できないため、それらの間には全単射がまったくありません。しかし、第 9 章が証明しているように、それらは同じ文を満たしています。一次文は、同型ではない一部の構造を区別できますが、すべてを区別できるわけではありません。

$n$ 要素では、$\{E\}$ の構造は $2^{n^2}$ 関係の 1 つであり、要素の順列が一方を他方にマッピングすると、2 つの関係は同型構造を与えます。各順列を試行するプログラムは、$n = 1, 2, 3$ の $2$、$10$、および $104$ クラスを見つけ、@exr:fol-relations-three は手動で $104$ を見つけます。

## プレネックスフォーム

数式の量化子は、いつでも前に移動できます。

::: definition def:fol-prenex (プレネックスフォーム)
数式が $Q_1 x_1 \, Q_2 x_2 \cdots Q_n x_n \, \theta$ の場合、式は **prenex 形式**になります。各 $Q_i$ は $\forall$ または $\exists$、変数 $x_1, \dots, x_n$ は個別であり、$\theta$ には量化子がありません。文字列 $Q_1 x_1 \cdots Q_n x_n$ は *プレフィックス*、$\theta$ は *マトリックス* です。
:::

::: lean def:fol-prenex
:::

たとえば、密度文 $\delta$ はプレネックス形式ではなく、$\forall x \, \forall y \, \exists z \, (x < y \to (x < z \wedge z < y))$ は論理的に同等のプレネックス式です。フォーミュラをプレネックスの形に持ち込む動きは次のとおりです。

::: lemma lem:fol-prenex-rules (移動量指定子)
$x$ を $x \notin \operatorname{FV}(\psi)$ の変数とします。したがって、左側の各式は右側の式と論理的に等価です。

1. $\neg \forall x \, \varphi$ および $\exists x \, \neg \varphi$; $\neg \exists x \, \varphi$ および $\forall x \, \neg \varphi$;
2. $\forall x \, \varphi \wedge \psi$ および $\forall x \, (\varphi \wedge \psi)$; $\exists x \, \varphi \wedge \psi$ および $\exists x \, (\varphi \wedge \psi)$; $\wedge$ の代わりに $\vee$ を使用する場合、および $\wedge$ または $\vee$ の左側に $\psi$ を使用する場合も同様です。
3. $\forall x \, \varphi \to \psi$ および $\exists x \, (\varphi \to \psi)$; $\exists x \, \varphi \to \psi$ および $\forall x \, (\varphi \to \psi)$;
4. $\psi \to \forall x \, \varphi$ および $\forall x \, (\psi \to \varphi)$; $\psi \to \exists x \, \varphi$と$\exists x \, (\psi \to \varphi)$。
:::

::: proof
パート 1 は @prop:fol-valid-examples のパート 3 です。他のものについては、$\mathfrak{A}$ と $s$ を修正し、$\psi$ が $x \notin \operatorname{FV}(\psi)$ 以降、@thm:fol-coincidence によって $s$ で成立するのとまったく同じときに $s(x \mid a)$ で成立することに注意してください。パート 3 の最初の等価性を証明します。残りは同様です。

$\mathfrak{A} \models (\forall x \, \varphi \to \psi)[s]$ と仮定します。一部の $a$ について $s(x \mid a)$ の下で $\varphi$ が失敗した場合、$\varphi \to \psi$ は $s(x \mid a)$ の下で保持され、$\exists x \, (\varphi \to \psi)$ は保持されます。それ以外の場合、$\forall x \, \varphi$ が成立するため、$\psi$ は $s$ の下で成立し、したがって各 $a$ の $s(x \mid a)$ の下でも成立します。 $A$ が空ではないため、存在する $a \in A$ を選択します。逆に、一部の $a$ については、$\varphi \to \psi$ が $s(x \mid a)$ の下に保持されるとします。 $\forall x \, \varphi$ が $s$ の下で成立する場合、$\varphi$ は $s(x \mid a)$ の下で成立するため、$\psi$ は $s(x \mid a)$ の下で成立し、したがって $s$ の下でも成立します。
:::

$\forall x \, \varphi \to \psi$ のルールは、$\neg \forall x \, \varphi \vee \psi$ と同様に量化子が含意の仮説に含まれるため、$\forall$ を $\exists$ に変換します。一部のルールでは、宇宙は空ではないという事実を利用しています。空のユニバースでは、$\psi$ が false の場合、$\forall x \, (\varphi \wedge \psi)$ は true、$\forall x \, \varphi \wedge \psi$ は false になります。これが、@def:fol-structure が空ではないユニバースを要求する理由の 1 つです。

::: theorem thm:fol-prenex (プレネックスフォーム)
各式 $\varphi$ は、同じ自由変数を持つ prenex 形式の式と論理的に同等です。
:::

::: proof
まず、各パーツ $\psi \leftrightarrow \chi$ を、論理的には @prop:fol-valid-examples のパーツ 1 と同等の $(\psi \to \chi) \wedge (\chi \to \psi)$ に置き換え、@lem:fol-replacement を使用します。 $\leftrightarrow$ のない数式で帰納法を使用するようになりました。各ステップで、新しい式には古い式と同じ自由変数があります。

アトミック式は空の接頭辞が付いた接頭辞形式です。 $\varphi = Q x \, \psi$、および $\psi$ がプレネックス式 $\psi^*$ と同等の場合、$\varphi$ は、@lem:fol-replacement による $Q x \, \psi^*$ と同等になります。変数 $x$ が $\psi^*$ のプレフィックスにある場合は、最初にその内部境界変数の名前を @prop:fol-renaming に変更します。その場合、$Q x \, \psi^*$ は prenex 形式になります。 $\varphi = \neg \psi$ および $\psi$ が $Q_1 x_1 \cdots Q_n x_n \, \theta$ と同等の場合、@lem:fol-prenex-rules のパート 1 は、$n$ 回適用され、$\neg$ を各量化子を超えて内側に移動し、各 $Q_i$ を切り替えます。

$\varphi = \psi \circ \chi$ と $\circ$ を $\wedge$、$\vee$、$\to$ のいずれかとし、$\psi^*$ と $\chi^*$ を $\psi$ と $\chi$ の接頭辞形式とします。 @prop:fol-renaming により、$\psi^*$ と $\chi^*$ のバインド変数の名前を新しい変数に変更します。これにより、一方の式のバインド変数がもう一方の式で発生せず、すべてのバインド変数が個別になります。では、$\psi^* = Q x \, \psi'$ にしましょう。次に $x \notin \operatorname{FV}(\chi^*)$、つまり @lem:fol-prenex-rules のパート 2 と 3 は、$Q x$ を $\psi^* \circ \chi^*$ の前に移動し、$\circ$ が $\to$ のときに切り替わります。 $\psi^*$ の各量化子に対してこれを繰り返し、次にパート 2 とパート 4 で $\chi^*$ の各量化子に対してこれを繰り返します。結果はプレネックス形式になります。
:::

::: lean thm:fol-prenex
:::

その証明はアルゴリズムです。 @fig:fol-prenex-steps は 1 つの式で実行します。

::: figure fig:fol-prenex-steps {fig=f2-fol-prenex-steps width=0.95}
$\forall x \, R(x, y) \to \neg \exists x \, R(y, x)$ のプレネックス形式をステップごとに説明します。各行は論理的にその上の行と等価です。右側にあるルールは、$\neg$ を内側に押し込み (パート 1)、$\forall x$ を $\exists x$ として仮説から引き出します (パート 3)。次に、2 番目にバインドされた $x$ の名前を $z$ に変更し、結論から $\forall z$ を取り出します (パート 4)。
:::

数式には多くの接頭辞形式があります。 @fig:fol-prenex-steps では、最初に $\forall z$ を取り出して、$\forall z \, \exists x \, (R(x, y) \to \neg R(y, z))$ を取得できます。接頭辞は、式の複雑さの最初の尺度を与えます。プレフィックスに $\forall$ のみを含むプレネックス式は *ユニバーサル* であり、$\exists$ のみを含むプレネックス式は *存在* です。 @exr:fol-universal-substructure により、構造内で真となる普遍文は各部分構造でも真となります。

::: check chk:fol-isomorphism
1. $(\{0, 1, 2\}, <)$ からそれ自体までのすべての同型写像を検索します。
2. $(\mathbb{N}, <)$ で真、$(\{0, 1, 2, 3\}, <)$ で偽となる文と、$(\{0, 1, 2, 3\}, <)$ で真、$(\mathbb{N}, <)$ で偽となる文を与えてください。
3. $\exists x \, R(x) \to \exists x \, S(x)$ を 2 つの異なる方法で prenex 形式に入力します。
:::
