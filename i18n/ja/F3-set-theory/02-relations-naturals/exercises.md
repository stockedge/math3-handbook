---
title: 演習
---

::: exercise exr:zrel-pairs-small {level=1}
$0 = \emptyset$、$1 = \{0\}$、$2 = \{0, 1\}$とします。各ペアを中括弧と名前 $0$、$1$、$2$ でセットとして記述し、その要素の数を指定します。

1. $(0, 0)$、$(0, 1)$、$(1, 0)$。
2. $(1, 2)$と$(2, 1)$。
3. $(\{0\}, 0)$。それはパート 1 またはパート 2 のペアの 1 つに等しいですか?
:::

::: exercise exr:zrel-three-four {level=1}
自然文字 $3$ および $4$ は、$\emptyset$ と中括弧のみで記述します。次に、$\bigcup 4$、$3 \cap 4$、および $4 \setminus 3$ を計算し、$3 \in 4$、$3 \subseteq 4$、および $4 \subseteq 3$ かどうかを判断します。
:::

::: exercise exr:zrel-which-transitive {level=1}
これらのセットのうち推移的なものはどれですか (@def:zrel-transitive)?推移的ではない各セットについて、要素ではない要素の要素を指定します。

1. $\{\{\emptyset\}\}$。
2. $\{\emptyset, \{\emptyset\}, \{\{\emptyset\}\}\}$。
3. $\{\emptyset, \{\{\emptyset\}\}\}$。
4. $\{0, 2\}$、フォン・ノイマンの自然派。
5. $\mathcal{P}(2)$。
:::

::: exercise exr:zrel-small-relation {level=1}
$A = \{0, 1, 2\}$ と $R = \{(0, 1), (1, 2), (2, 2)\}$ とします。 $\operatorname{dom} R$、$\operatorname{ran} R$、$R^{-1}$、$R \circ R$、$R[\{0, 1\}]$、および $R \restriction \{0\}$ を計算します。 $R$は$A$から$A$への関数ですか? $R^{-1}$ですか？
:::

::: exercise exr:zrel-pair-coordinates {level=2}
@thm:zrel-pair の 2 番目の証明を座標とともに与えます。 $p = (a, b)$ のペアについて、次の事実を示してください。

1. $\bigcap p = \{a\}$ であるため、$a$ は $\bigcap p$ の唯一の要素です。
2. $\bigcup p$ に要素が 1 つある場合は、$b = a$ になります。 $\bigcup p$ に 2 つの要素がある場合、$b$ は、$\bigcap p$ にない $\bigcup p$ の要素です。

次に、パーツ 1 と 2 で、$(a, b) = (c, d)$ のときに $a = c$ と $b = d$ が与えられる理由を説明します。
:::

::: exercise exr:zrel-other-pair {level=2}
$\langle a, b \rangle = \{a, \{a, b\}\}$ にしましょう。基礎の公理を使用して、$\langle a, b \rangle = \langle c, d \rangle$ が $a = c$ および $b = d$ を暗黙的に示すことを示します。 (ヒント: $a \ne c$ の場合は、$a = \{c, d\}$ と $c = \{a, b\}$。@thm:zfc-no-self-member を使用します。)
:::

::: exercise exr:zrel-union-pair {level=2}
$p = (a, b)$ にしましょう。

1. $\bigcup p$、$\bigcup \bigcup p$、および $\bigcap \bigcap p$ を計算します。
2. $a = \bigcup \bigcap p$ を表示します。 $a \ne b$ のときに成立する、同じスタイルの $\bigcup$、$\bigcap$、$\setminus$ の $b$ の式を見つけます。
3. $R$ をリレーションとします。 $\operatorname{dom} R \cup \operatorname{ran} R = \bigcup \bigcup R$ を表示します。
:::

::: exercise exr:zrel-transitive-union {level=2}
セット $x$ のこれら 3 つの条件が同等であることを示します。$x$ は推移的です。 $\bigcup x \subseteq x$; $x \subseteq \mathcal{P}(x)$。次に、$x$ が推移的である場合、$S(x)$ と $\mathcal{P}(x)$ も推移的であることを示します。これを使用して、それぞれの自然が推移的であることを帰納法によって証明します。
:::

::: exercise exr:zrel-no-self-member-nat {level=2}
この演習では基礎の公理を使用しないでください。 $n$ の帰納法により、各 $n \in \omega$ の $n \notin n$ を証明します。 (ヒント: $S(n) \in S(n)$ の場合、$S(n) \in n$ または $S(n) = n$。$n$ は推移的であることを使用します。@prop:zrel-nat-transitive の証明は根拠なしで示しています。)
:::

::: exercise exr:zrel-codes {level=2 compute=true}
アッカーマン コード @sec:zfc-hereditarily-finite、@alg:zrel-nat、@alg:zrel-pair を使用します。

1. 自然数 $0$ から $4$ のコードと、$5$ のコードの小数桁数を計算します。
2. $(0, 0)$、$(0, 1)$、$(1, 0)$、$(1, 1)$、および $(0, 2)$ のペアのコードを計算します。
3. $(2, 3)$のコードが$2^8 + 2^{2056}$であることを示し、その10進数の桁数を求めます。
:::

::: exercise exr:zrel-recursion-proof {level=3}
@thm:zrel-recursionの2回目の証明を@sec:zrel-recursionの3ステップで書きます。各 $j \in k$ の一部の $k \in \omega$、$h(0) = a$、および $h(S(j)) = g(h(j))$ のドメインが $S(k)$ である場合、関数 $h$ を近似として呼び出します。

1. $k$ の帰納法により、各 $k$ に対して、ドメイン $S(k)$ の近似が 1 つだけ存在することを証明します。
2. 2 つの近似がそれらの領域の交差部分で一致することを証明します。
3. $H$ を近似値のセットとする。 $H$ が集合であること、$f = \bigcup H$ が $\omega$ から $X$ までの関数であること、2 つの規則を満たすこと、およびそのような関数がこれだけであることを示してください。
:::

::: exercise exr:zrel-subset-member {level=3}
$m, n \in \omega$ の場合、$m \subsetneq n$ は $m \in n$ を意味することを証明します。 (ヒント: $\omega$ での注文は合計 (@prop:nq-nat-order) です。@prop:zrel-order-membership を使用してください。)
:::

::: exercise exr:zrel-transitive-subsets {level=3}
1. 自然の各要素が自然であることを示します。
2. $X \subseteq \omega$ を推移的な集合とする。 $X = \omega$ または $X \in \omega$ であることを証明してください。 (ヒント: $X \ne \omega$ の場合、$n$ を $\omega \setminus X$ の最小要素とし、$X = n$ を示します。)
3. 自然数はまさに推移集合 $x \subseteq \omega$ と $x \ne \omega$ であると推測します。
:::

::: exercise exr:zrel-finite-sequences {level=3}
自然数の有限シーケンスは、ある $n \in \omega$ に対する関数 $f \colon n \to \omega$ です。 $\omega^{<\omega}$ を自然数の有限シーケンスのクラスとする。

1. $\omega^{<\omega}$ が $\mathcal{P}(\omega \times \omega)$ から分離して集合であることを示します。
2. セット $\omega^n$ から置換と結合を使用して 2 番目の証明を与えます。
3. 有限シーケンス $f$ と $f \subseteq 2 \times 2$ をペアのセットとして書き込みます。何人いますか？
:::

::: exercise exr:zrel-kuratowski-order {level=4 source=kuratowski1921}
Kuratowski の 1921 年の論文 [@kuratowski1921] では、$M$ のサブセットのファミリー $\mathcal{M}$ によるセット $M$ の順序について説明しています。彼の条件には次のようなものがあります: (a) $\mathcal{M}$ の任意の 2 つのメンバーは $\subseteq$ によって比較されます。 (b) 個別の $x, y \in M$ の場合、$\mathcal{M}$ の一部のメンバーにはそれらの一方が含まれ、他方は含まれません。次に、$\mathcal{M}$ の一部のメンバーに $x$ ではなく $y$ が含まれる場合、$x < y$ を置きます。

1. $\mathcal{M}$ が (a) と (b) を満たすようにします。 $<$ が $M$ 上の厳密な全順序であることを示します。これは非帰納的で推移的であり、任意の 2 つの異なる要素は比較可能です。
2. $<$ を有限集合 $M$ の厳密な合計順序とし、$\mathcal{M}$ を $x \in M$ の最終セグメント $\{y \in M : x \le y\}$ のファミリーとします。 $\mathcal{M}$ が (a) と (b) を満たし、命令 $<$ を返すことを示します。
3. 論文の後半で、Kuratowski は、最初に $a$ との順序ペアをファミリー $\{\{a, b\}, \{a\}\}$ とみなします。これが Kuratowski ペア $(a, b)$ であり、$a < b$ を持つ次数の最初のセグメント $\{y : y \le x\}$ のファミリーであることを示します。
:::

::: exercise exr:zrel-dedekind-chains {level=4 source=dedekind1888}
Dedekind [@dedekind1888] はマップ $\varphi \colon S \to S$ を操作します。部品 $K \subseteq S$ は、$\varphi[K] \subseteq K$ の場合はチェーンであり、部品 $A$ のチェーン $A_0$ は、$A$ を含むすべてのチェーンの交差部分です。 $N$ が $\{e\}$ の連鎖であるような単射写像 $\varphi \colon N \to N$ と要素 $e \in N \setminus \varphi[N]$ がある場合、集合 $N$ を *デデキント システム* と呼びます。デデキントの用語は *einfach unendlich* です。

1. $\omega$ がデデキント星系であることを、マップ $s$ と $e = 0$ で示します。 $\{0\}$ のチェーンを @def:zrel-omega と比較してください。
2. $\varphi[S] \ne S$ を含む単射写像 $\varphi \colon S \to S$ がある場合は、$S$ Dedekind 無限を呼び出します。 $S$ にデデキント系のサブセットがある場合に限り、$S$ がデデキント無限であることを示します。
3. 無限の集合が存在することを示すために、デデキントは彼の思考の対象となり得るすべてのものの全体性を使用します。なぜ ZF はこの引数を使用できないのでしょうか?どの公理がその代わりとなるでしょうか?
:::
