---
title: 無限と置き換え
---

セクション 1.3 と 1.4 の公理が $\emptyset$ から与える各集合は有限です。ペアリング、和集合、べき集合は有限集合を有限集合にし、分離すると集合が小さくなります。したがって、これらの公理はいずれも無限集合を与えず、セクション 1.7 はそれらが不可能であることを示しています。このセクションでは 2 つの公理を追加します。無限の公理は 1 つの無限集合を与えます。置換の公理は、数式が定義する任意の関数の下での集合のイメージを与えます。

## 帰納集合と無限

セット $x$ の場合、$x$ の *後継* である $S(x) = x \cup \{x\}$ とします。ペアと合体によるセットです。 $\emptyset$から後継者が与える
$$ \emptyset, \quad S(\emptyset) = \{\emptyset\}, \quad S(\{\emptyset\}) = \{\emptyset, \{\emptyset\}\}, \quad \{\emptyset, \{\emptyset\}, \{\emptyset, \{\emptyset\}\}\}, \quad \dots $$
これらのセットには $0, 1, 2, 3, \dots$ 要素があります。第 2 章では、これらを $n + 1 = S(n)$ と自然数 $0, 1, 2, 3, \dots$ にします。

::: definition def:zfc-inductive (誘導集合)
各 $x \in I$ の $\emptyset \in I$ および $S(x) \in I$ の場合、集合 $I$ は **帰納集合** です。
:::

::: lean def:zfc-inductive
:::

帰納セットには、$\emptyset$、$S(\emptyset)$、$S(S(\emptyset))$ などが含まれます。これらの集合はすべて異なるため (@exr:zfc-successors-differ)、帰納集合は無限になります。これまでの公理には、それが存在するとは言えません。

::: definition def:zfc-infinity (無限の公理)
**無限の公理**は、帰納集合が存在することを示しています。
$$ \exists I \, \bigl( \emptyset \in I \wedge \forall x \, (x \in I \to S(x) \in I) \bigr) . $$
:::

::: lean def:zfc-infinity
:::

式中、$\emptyset \in I$ は $\exists e \, (e \in I \wedge \forall z \, \neg (z \in e))$ を表し、$S(x) \in I$ は同種の式を表します。帰納集合には、集合 $\emptyset, S(\emptyset), \dots$ よりも多くの要素を含めることができます。最小帰納集合には他に集合はありません。これはすべての帰納集合の共通部分であり、@prop:zfc-intersection-set による集合です。 1 つの帰納集合 $I$ を選択し、次のようにします。
$$ \omega = \{x \in I : x \in J \text{ for each inductive set } J\} . $$
第 2 章では、$\omega$ が帰納的であること、すべての帰納的集合に含まれること、およびそれが F1 の集合 $\mathbb{N}$ であることを、帰納原理を用いて証明します。ここではその存在だけが必要です。

## 交換

$A$ をセット、$F$ をクラス関数とし、各 $x \in A$ に対して $\psi(x, y)$ を持つ $y$ が 1 つだけ存在するような式 $\psi(x, y)$ で与えられます。この$y$を$F(x)$と書きます。画像の$F[A] = \{F(x) : x \in A\}$はセットですか？これまでの公理はそうは言っていません。分離には、すべての値 $F(x)$ を含むセットが必要ですが、値を与えるものはありません。

::: definition def:zfc-replacement (置換の公理スキーム)
**置換の公理スキーマ**には、$B$ が自由ではない式 $\psi(x, y, p_1, \dots, p_k)$ ごとに 1 つの公理があります。すべての $p_1, \dots, p_k$ と $A$ について、各 $x \in A$ に $\psi(x, y, p_1, \dots, p_k)$ を持つ $y$ が 1 つだけある場合、一部のセット $B$ には各 $x \in A$ のこの $y$ が含まれます。
:::

::: lean def:zfc-replacement
:::

分離すると、$B$ は画像 $F[A] = \{y \in B : \exists x \in A \; \psi(x, y)\}$ を与えます。したがって、置き換えると、クラス関数の下にあるセットのイメージはセットであると言えます。 $A$ の各要素 $x$ を $F(x)$ に置き換えると、結果は再びセットになります。 @fig:zfc-replacement に画像が表示されます。

::: figure fig:zfc-replacement {fig=f3-zfc-replacement width=0.9}
交換。数式で与えられるクラス関数 $F$ は、左側のセット $A$ の各要素を右側のクラス $\mathbf{V}$ のセットに送信します。値はセット $F[A]$ を形成し、境界線で描画されます。 $A$ の 2 つの要素は同じ値を持つ可能性があるため、$F[A]$ は $A$ よりも少ない要素を持つことができますが、それ以上の要素を持つことはできません。
:::

::: example ex:zfc-replacement-tower (交換が必要なセット)
それぞれの $n \in \omega$ を $F(0) = \omega$ および $F(n + 1) = \mathcal{P}(F(n))$ とします。置き換えると、画像 $\{\omega, \mathcal{P}(\omega), \mathcal{P}(\mathcal{P}(\omega)), \dots\}$ が集合となり、その和集合が各 $\mathcal{P}^n(\omega)$ よりも大きな集合となります。置換を使用するには、「$y = F(n)$」という式 $\psi(n, y)$ が必要です。第 2 章では、再帰定理: $k < n$、$f(n) = y$ ごとにドメイン $S(n)$、$f(0) = \omega$、$f(k + 1) = \mathcal{P}(f(k))$ を持つ関数 $f$ がある場合、$y = F(n)$ と書きます。置き換えがなければ、ゼルメロの公理はこの集合が存在することを証明しません (@exr:zfc-fraenkel)。
:::

置換は、ZFC の文字 F が表す公理です。これには、以前の 2 つの公理も含まれています。

::: proposition prop:zfc-replacement-separation (代替品からの分離)
それぞれの分離公理は、置換公理と $\emptyset$ の存在から導かれます。
:::

::: proof
$A$ を集合、$\varphi(x)$ を式とします。 $\varphi$ を満たす $x \in A$ がない場合は、$\{x \in A : \varphi(x)\} = \emptyset$ になります。それ以外の場合は、$a \in A$ を $\varphi(a)$ で修正して、
$$ \psi(x, y) \;=\; (\varphi(x) \wedge y = x) \vee (\neg \varphi(x) \wedge y = a) . $$
各 $x \in A$ には、そのような $y$ が 1 つだけ存在します。つまり、$\varphi(x)$ の場合はセット $x$ 自体、それ以外の場合は $a$ です。したがって、$\psi$ は $A$ にクラス関数 $F$ を定義します。そのイメージ $F[A]$ には、$\varphi(x)$ を含む各 $x \in A$ と、$\varphi$ を満たす値 $a$ が含まれています。他には何も含まれていません。ということで$F[A] = \{x \in A : \varphi(x)\}$、交換によるセットです。
:::

::: lean prop:zfc-replacement-separation
:::

::: proposition prop:zfc-pairing-from-replacement (交換からのペアリング)
ペアリングの公理は、置換、べき乗集合、および $\emptyset$ の存在の公理から得られます。
:::

::: proof
セット $\mathcal{P}(\mathcal{P}(\emptyset)) = \{\emptyset, \{\emptyset\}\}$ には 2 つの要素があります。 $a$ と $b$ をセットとし、$\psi(x, y)$ を $(x = \emptyset \wedge y = a) \vee (x \ne \emptyset \wedge y = b)$ とします。値 $a$ および $b$ を持つ $\{\emptyset, \{\emptyset\}\}$ のクラス関数を定義しているため、置き換えることにより $\{a, b\}$ がセットになります。
:::

::: lean prop:zfc-pairing-from-replacement
:::

したがって、置換が得られれば、公理として分離とペアリングは必要ありません。ほとんどの書籍では、使いやすく、理論の各部分が何を行うかを示すため、これらが保持されています。 @fig:zfc-axiom-map は、どの公理がどれを証明するかを示します。

::: figure fig:zfc-axiom-map {fig=f3-zfc-axiom-map width=0.9}
どの公理がどれを証明するか。公理のグループから公理への矢印は、そのグループがそれを証明していることを示します。空のセットとの交換は分離を証明し、冪集合との交換はペアリングを証明します。任意の集合との分離は空集合であることを証明します。無限と結合は他のものから続くものではありません。
:::

::: check chk:zfc-infinity-replacement
1. $S(S(S(\emptyset)))$ を書き出して、その要素を数えます。
2. $\{\emptyset, \{\emptyset\}\}$ セットは誘導性ですか?理由を述べてください。
3. $F(x) = \{x\}$ にしましょう。 $F[\{\emptyset, \{\emptyset\}\}]$とは何ですか？交換が必要ですか、それともペアリングとユニオンで十分ですか?
:::
