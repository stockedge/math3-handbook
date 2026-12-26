---
title: セットとしての製品と関係
---

F1 では、デカルト積 $A \times B$ は、$(a, b)$ と $a \in A$ および $b \in B$ (@def:cartesian-product) のすべてのペアのセットでした。ここで、ペアはセットであるため、これらのペアのコレクションがセットであるかどうかを尋ねる必要があります。第 1 章の公理はそれを直接形成しません。すべてのペアを含むセットが見つかった場合、分離によってより大きなセットからそれを切り出すことができます。累乗集合公理は 1 を与えます。

## 製品

::: proposition prop:zrel-product-set (商品はセットです)
すべてのセット $A$ および $B$ に対して、要素が $(a, b)$ と $a \in A$ および $b \in B$ のペアであるセットが 1 つだけ存在します。
:::

::: proof
$a \in A$ と $b \in B$ とします。次に、$\{a\}$ と $\{a, b\}$ は $A \cup B$ のサブセットであるため、$\mathcal{P}(A \cup B)$ の要素になります。したがって、$(a, b) = \{\{a\}, \{a, b\}\}$ は $\mathcal{P}(A \cup B)$ のサブセットであり、$\mathcal{P}(\mathcal{P}(A \cup B))$ の要素です。式 $\exists a \in A \; \exists b \in B \; z = (a, b)$ で分離すると、このセットからこの種のペアである要素 $z$ が切り出されます。拡張性により、そのようなセットは 1 つだけ存在します。
:::

::: lean prop:zrel-product-set
:::

::: definition def:zrel-product (製品)
$A$ と $B$ のセットの *製品* は、@prop:zrel-product-set のセットです。
$$ A \times B = \{z \in \mathcal{P}(\mathcal{P}(A \cup B)) : \exists a \in A \; \exists b \in B \; z = (a, b)\} . $$
:::

::: lean def:zrel-product
:::

証明では、$A \cup B$ のペアリングとユニオン、2 回のべき乗集合、1 回の分離、および一意性の拡張性という 5 つの公理を使用します。 @fig:zrel-product-insideは小型ケースのサイズを示しています。 $\mathcal{P}(\mathcal{P}(A \cup B))$のセットは大きく、製品はその一部です。

::: figure fig:zrel-product-inside {fig=f3-zrel-product-inside width=0.95}
$A = \{a, b\}$と$B = \{c\}$のダブル冪集合内の商品です。左: $A \cup B = \{a, b, c\}$ の 8 つのサブセット。アクセントカラーの 4 つはペアで表示されます。右: $\mathcal{P}(\mathcal{P}(A \cup B))$ には $2^8 = 256$ 要素があります。分離により、$(a, c)$ と $(b, c)$ のペアである 2 つが維持され、$(a, a)$ のペアであるが $a \notin B$ を持つ $\{\{a\}\}$ などのセットが削除されます。
:::

::: example ex:zrel-product-small (小さな製品)
$A = \{0, 1\}$ と $B = \{0\}$ を、$0 = \emptyset$ と $1 = \{0\}$ とします。それから
$$ A \times B = \{(0, 0), (1, 0)\} = \{\{\{0\}\}, \{\{1\}, \{0, 1\}\}\} . $$
$m$ 要素を含むセットと $n$ 要素を含むセットの積には、F1 (@prop:sets-product-size) のように、$mn$ 要素が含まれます。これは、@thm:zrel-pair によって、$a$ と $b$ の異なる選択が異なるペアを与えるためです。
:::

## 関係

F1 は、$A \times B$ のサブセットを $A$ から $B$ (@def:relation) までの関係と呼びました。 ZFC では、最初に $A$ と $B$ に名前を付けずに関係について話したいので、任意のペアのセットを関係と呼びます。

*関係* は、すべての要素が順序付けされたペアであるセット $R$ です。 $(x, y) \in R$ を $x \mathrel{R} y$ と書きます。その *ドメイン* と *範囲* は次のとおりです。
$$ \operatorname{dom} R = \{x : \exists y \; (x, y) \in R\}, \qquad \operatorname{ran} R = \{y : \exists x \; (x, y) \in R\} . $$

これらはクラスとして記述されます。セットですか？分離にはそれらを含むセットが必要ですが、結合公理はそれを与えます。 $(x, y) \in R$ の場合は $\{x, y\} \in (x, y)$、したがって $\{x, y\} \in \bigcup R$、そして $x, y \in \bigcup \bigcup R$ となります。それで
$$ \operatorname{dom} R = \{x \in \textstyle\bigcup \bigcup R : \exists y \; (x, y) \in R\}, $$
$\operatorname{ran} R$も同様です。どちらも分離してセットとなり、$R \subseteq \operatorname{dom} R \times \operatorname{ran} R$となります。

::: example ex:zrel-union-union (関係の結合)
$R = \{(0, 1), (1, 2)\}$ を $2 = \{0, 1\}$ とします。ペアの要素は $\{0\}$、$\{0, 1\}$、$\{1\}$、$\{1, 2\}$ であるため、
$$ \textstyle\bigcup R = \{\{0\}, \{0, 1\}, \{1\}, \{1, 2\}\}, \qquad \bigcup \bigcup R = \{0, 1, 2\} . $$
ここで、$\operatorname{dom} R = \{0, 1\}$ と $\operatorname{ran} R = \{1, 2\}$、および $\bigcup \bigcup R$ はそれらの結合です。これは各関係に当てはまります。1 つの共用体はペアを開き、2 番目の共用体はセット $\{x\}$ と $\{x, y\}$ を開きます。
:::

## 関係に対する操作

リレーションに対する F1 の操作でも同様にセットが得られます。それぞれの新しい関係は、私たちがすでに持っている製品から切り離されることによって切り取られます。

- $R$ の *逆* は、$\operatorname{ran} R \times \operatorname{dom} R$ のサブセットである $R^{-1} = \{(y, x) : (x, y) \in R\}$ です。
- $R$ と $S$ の *構成* は、$\operatorname{dom} R \times \operatorname{ran} S$ のサブセットである $S \circ R = \{(x, z) : \exists y \; ((x, y) \in R \wedge (y, z) \in S)\}$ です。
- セット $C$ に対する $R$ の *制限* は、$R$ のサブセットである $R \restriction C = \{(x, y) \in R : x \in C\}$ です。
- $R$ の下の $C$ の *イメージ* は、$\operatorname{ran} R$ のサブセットである $R[C] = \{y : \exists x \in C \; (x, y) \in R\}$ です。

各行で中括弧内のセットはクラスとして記述され、その後の単語はそれを含むセットの名前を示します。その集合から分離すると、集合としての新しい関係が得られます。これが章全体のパターンです。コレクションがセットであることを示すために、それを含むセットを見つけて切り取ります。

## 同値関係と商

$A$ の同値関係は、F1、第 6 章にあるように、帰納的、対称的、推移的な関係 $E \subseteq A \times A$ です。 $a \in A$ のクラスは、分離による $A$ のサブセットである $[a] = \{x \in A : x \mathrel{E} a\}$ です。商セットはクラスのセットです。
$$ A/E = \{X \in \mathcal{P}(A) : \exists a \in A \; X = [a]\} . $$
各クラスは $A$ のサブセットであるため、商は $\mathcal{P}(A)$ から切り出されます。これはセクション 2.7 で $\mathbb{Z}$ と $\mathbb{Q}$ を構築するステップであるため、F1 の商 (@def:quotient-set) は ZF のセットになります。

::: check chk:zrel-relations
1. $\{0, 1\} \times \{1\}$ の要素を Kuratowski ペアとしてリストします。
2. $R = \{(0, 1), (1, 1)\}$ の場合、$\bigcup R$、$\bigcup \bigcup R$、$\operatorname{dom} R$、および $R^{-1}$ を計算します。
3. どの集合でリレーション $R$ に対して分離によって $R \circ R$ が見つかりますか?
:::
