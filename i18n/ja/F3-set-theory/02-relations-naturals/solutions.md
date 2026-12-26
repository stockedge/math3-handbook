---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:zrel-pairs
1. $(1, 1) = \{\{1\}\} = \{\{\{\emptyset\}\}\}$、および$(0, \{1\}) = \{\{0\}, \{0, \{1\}\}\} = \{\{\emptyset\}, \{\emptyset, \{\{\emptyset\}\}\}\}$。
2. $a = b$ の場合、両方のセットは $\{\{a\}\}$ になります。逆に$\{\{b\}, \{a, b\}\} = \{\{a\}, \{a, b\}\}$とします。その場合、$\{b\}$ は $\{a\}$ または $\{a, b\}$ になります。最初のケースでは $b = a$ です。 2 番目のケースでは $a \in \{b\}$ なので、$a = b$ になります。
3. いいえ。$p = (a, b)$ ペアの場合、セット $\bigcap p = \{a\}$ は空ではありません。こちらは$\bigcap \{\{0\}, \{1\}\} = \{0\} \cap \{1\} = \emptyset$。
:::

::: answer chk:zrel-relations
1. $\{0, 1\} \times \{1\} = \{(0, 1), (1, 1)\} = \{\{\{0\}, \{0, 1\}\}, \{\{1\}\}\}$。
2. $R = \{\{\{0\}, \{0, 1\}\}, \{\{1\}\}\}$、つまり $\bigcup R = \{\{0\}, \{0, 1\}, \{1\}\}$ と $\bigcup \bigcup R = \{0, 1\}$。 $\operatorname{dom} R = \{0, 1\}$と$R^{-1} = \{(1, 0), (1, 1)\}$も。
3. $\operatorname{dom} R \times \operatorname{ran} R$で。 $\bigcup \bigcup R$から$\operatorname{dom} R$と$\operatorname{ran} R$を分離して切り出したので、@prop:zrel-product-setでセットになります。
:::

::: answer chk:zrel-functions
1. $0$ には $1$ と $0$ という 2 つの値があるため、最初のセットは関数ではありません。 2 番目のセットは、$\{0, 1\}$ から $1$ を含む任意のセットへの関数です。これは、値 $1$ の定数関数です。
2. $3^2 = 9$関数があります。そのうちの 2 つは $\{(0, 0), (1, 0)\}$ と $\{(0, 2), (1, 1)\}$ です。
3. 本製品は、$\{0, 1\}$の機能$f$と$f(0) = 0$、$f(1) \in \{0, 1\}$をセットにしたものです。 $\{\{(0, 0), (1, 0)\}, \{(0, 0), (1, 1)\}\}$です。
:::

::: answer chk:zrel-von-neumann
1. $3 = \{\emptyset, \{\emptyset\}, \{\emptyset, \{\emptyset\}\}\}$。 $0$、$1$、$2$ 要素があるため、3 つの要素は異なります。
2. それは推移的です。要素 $\{\emptyset\}$ には要素 $\emptyset$ があり、$\{\{\emptyset\}\}$ には要素 $\{\emptyset\}$ があり、両方ともセット内にあります。それは自然なことではありません。その要素 $\{\{\emptyset\}\} = \{1\}$ は $0$ ではなく、$0$ を含みません。最初の質問 @chk:zrel-recursion では、$\{1\}$ は不自然です。しかし、自然の各要素は自然です (@exr:zrel-transitive-subsets)。
3. $\bigcup S(n) = \bigcup (n \cup \{n\}) = \bigcup n \cup n$。 $n$ は推移的であるため、$\bigcup n \subseteq n$、したがって $\bigcup S(n) = n$ になります。
:::

::: answer chk:zrel-recursion
1. $A = \{n \in \omega : n = 0 \text{ or } 0 \in n\}$ にしましょう。続いて$0 \in A$。 $n \in A$にしましょう。 $n = 0$の場合は$0 \in \{n\} \subseteq S(n)$。 $0 \in n$の場合は$0 \in n \subseteq S(n)$。つまり、$S(n) \in A$、$A = \omega$ by @thm:zrel-omega-induction。
2. 値は、$f(0) = 0$、$f(1) = 2$、および $f(2) = 4$ です。つまり、$f_0 = \{(0, 0)\}$、$f_1 = \{(0, 0), (1, 2)\}$、$f_2 = \{(0, 0), (1, 2), (2, 4)\}$です。
3. $s$ が単射であることの証明。 $m \in n$ と $n \in m$ から、$m \in m$ が得られます。$m$ は推移的であるため、$n \in m$ は $n \subseteq m$ を与え、したがって $m \in n \subseteq m$ になります。
:::

::: answer chk:zrel-arithmetic
1. まずは$0 + 2 = 0 + S(1) = S(0 + 1) = S(S(0 + 0)) = S(S(0)) = 2$。それから
$$ 2 \cdot 2 = 2 \cdot S(1) = 2 \cdot 1 + 2 = 2 \cdot S(0) + 2 = (2 \cdot 0 + 2) + 2 = (0 + 2) + 2 = 2 + 2 = 4 , $$
@ex:zrel-two-plus-twoから$2 + 2 = 4$と。
2. $2 < 4$、つまり$2 \in 4$。 $4 < 2$ は false なので、$4 \notin 2$。
3. Foundation は要素 $y \in X$ に $y \cap X = \emptyset$ を与えます。ここでは$2 \cap X = \emptyset$、一方$3 \cap X = \{2\}$と$5 \cap X = \{2, 3\}$です。つまり、$y = 2$、$X$の最小要素です。
:::

::: answer chk:zrel-number-sets
1. 整数 $0$ はクラス $[(0, 0)] = \{(a, a) : a \in \omega\}$ です。その要素のうちの 3 つは、$(0, 0)$、$(1, 1)$、および $(2, 2)$ です。
2. $\mathcal{P}(\mathbb{Q})$用の冪集合と、その中のカット用の分離。
3. $C = \{q \in \mathbb{Q} : q < 1\}$ にしましょう。次に、$0 \in C$ と $1 \notin C$、つまり $C \ne \emptyset$ と $C \ne \mathbb{Q}$ です。 $q < 1$ と $r < q$ の場合は、$r < 1$。 $q \in C$ の場合は $q < \frac{q + 1}{2} < 1$ となるため、$C$ には最大の要素はありません。
:::

::: answer chk:zrel-lean
1. `example (A B a b : ZFSet) : ZFSet.pair a b ∈ ZFSet.prod A B ↔ a ∈ A ∧ b ∈ B := ZFSet.pair_mem_prod`。
2. 別離。 `ZFSet.sep` は、$\mathcal{P}(A \times B)$ から機能を削除します。
3. `Ordinal.toZFSet 2` は `{∅, {∅}}`、セット $2 = \{0, 1\}$ です。
:::

## 演習

::: solution exr:zrel-pairs-small
1. $(0, 0) = \{\{0\}\} = \{1\}$、要素が 1 つあります。 $(0, 1) = \{\{0\}, \{0, 1\}\} = \{1, 2\}$、2 つの要素があります。 $(1, 0) = \{\{1\}, \{1, 0\}\} = \{\{1\}, 2\}$、2 つの要素があります。
2. $(1, 2) = \{\{1\}, \{1, 2\}\}$と$(2, 1) = \{\{2\}, \{1, 2\}\}$。それぞれに 2 つの要素があります。
3. $\{0\} = 1$ なので、$(\{0\}, 0)$ のペアは $(1, 0) = \{\{1\}, 2\}$ になります。
:::

::: solution exr:zrel-three-four
$3 = \{\emptyset, \{\emptyset\}, \{\emptyset, \{\emptyset\}\}\}$と$4 = \{\emptyset, \{\emptyset\}, \{\emptyset, \{\emptyset\}\}, \{\emptyset, \{\emptyset\}, \{\emptyset, \{\emptyset\}\}\}\}$。

$\bigcup 4 = 0 \cup 1 \cup 2 \cup 3 = 3$、$3 \cap 4 = 3$、$4 \setminus 3 = \{3\}$。 $3 \in 4$と$3 \subseteq 4$も。ただし、$3 \in 4$と$3 \notin 3$以来、$4 \not\subseteq 3$。
:::

::: solution exr:zrel-which-transitive
1. 非推移的: $\emptyset \in \{\emptyset\}$、$\{\emptyset\}$ は要素ですが、$\emptyset$ は要素ではありません。
2. @chk:zrel-von-neumann のように推移的。
3. 推移的ではありません: $\{\emptyset\} \in \{\{\emptyset\}\}$ ですが、$\{\emptyset\}$ は要素ではありません。
4. 推移的ではありません: $1 \in 2$、ただし $1 \notin \{0, 2\}$。
5. $\mathcal{P}(2) = \{0, 1, \{1\}, 2\}$。その要素の要素は $0$ と $1$ で、両方とも $\mathcal{P}(2)$ にあります。したがって推移的です。 @exr:zrel-transitive-union は一般的にこれを示します。
:::

::: solution exr:zrel-small-relation
$\operatorname{dom} R = \{0, 1, 2\}$、$\operatorname{ran} R = \{1, 2\}$、$R^{-1} = \{(1, 0), (2, 1), (2, 2)\}$。

$R \circ R$ の場合は、$R$ の 2 つの手順 ($0 \to 1 \to 2$、$1 \to 2 \to 2$、および $2 \to 2 \to 2$) に従います。つまり$R \circ R = \{(0, 2), (1, 2), (2, 2)\}$。 $R[\{0, 1\}] = \{1, 2\}$と$R \restriction \{0\} = \{(0, 1)\}$も。

$0$、$1$、$2$ のそれぞれが正確に 1 つのペアの最初の座標であるため、$R$ は $A$ から $A$ までの関数です。 $R^{-1}$ は異なります。$0$ はそのドメインに存在せず、$2$ には $1$ と $2$ の 2 つの値があります。
:::

::: solution exr:zrel-pair-coordinates
1. $a = b$ の場合は、$p = \{\{a\}\}$ と $\bigcap p = \{a\}$。 $a \ne b$の場合は$\bigcap p = \{a\} \cap \{a, b\} = \{a\}$。
2. $\bigcup p = \{a\} \cup \{a, b\} = \{a, b\}$。 $a = b$ の場合は、要素が 1 つだけあります。要素が 2 つある場合は、$\bigcup p \setminus \bigcap p = \{a, b\} \setminus \{a\} = \{b\}$ になります。

では、$p = (a, b) = (c, d)$ にしてみましょう。パート 1 では、$\{a\} = \bigcap p = \{c\}$、つまり $a = c$ です。 $\bigcup p$ に要素が 1 つある場合、パート 2 によって $b = a$ と $d = c$、つまり $b = d$ になります。 2 つの要素がある場合、$b$ と $d$ は両方とも $\bigcup p \setminus \bigcap p$ の要素であるため、$b = d$ になります。
:::

::: solution exr:zrel-other-pair
$\{a, \{a, b\}\} = \{c, \{c, d\}\}$ にしましょう。

最初に $a = c$ を示します。 $a \ne c$ の場合、$a \in \{c, \{c, d\}\}$ は $a = \{c, d\}$ を与え、$c \in \{a, \{a, b\}\}$ は $c = \{a, b\}$ を与えます。次に$c \in a$と$a \in c$。このループは @thm:zfc-no-self-member によって禁止されています。

つまり、$a = c$、および$\{a, \{a, b\}\} = \{a, \{a, d\}\}$です。左側の要素 $\{a, b\}$ は $a$ または $\{a, d\}$ です。 $\{a, b\} = a$ の場合は、$a \in a$ になります。これは禁止されています。つまり$\{a, b\} = \{a, d\}$。 $b = a$の場合は、$\{a\} = \{a, d\}$と$d = a = b$。 $b \ne a$ の場合、$b \in \{a, d\}$ は $b = d$ になります。
:::

::: solution exr:zrel-union-pair
1. $\bigcup p = \{a, b\}$と$\bigcup \bigcup p = a \cup b$。 @exr:zrel-pair-coordinates、$\bigcap p = \{a\}$、つまり $\bigcap \bigcap p = a$ によって。
2. $\bigcup \bigcap p = \bigcup \{a\} = a$。 $a \ne b$なら$\bigcup p \setminus \bigcap p = \{b\}$、つまり$b = \bigcup (\bigcup p \setminus \bigcap p)$。
3. $(x, y) \in R$ にしましょう。次に、$\{x, y\} \in (x, y) \in R$、つまり $\{x, y\} \in \bigcup R$、そして $x, y \in \bigcup \bigcup R$ となります。逆に$z \in w \in p \in R$とします。次に、一部の $x$ および $y$ については $p = (x, y)$、$w$ は $\{x\}$ または $\{x, y\}$ になります。つまり、$z = x \in \operatorname{dom} R$または$z = y \in \operatorname{ran} R$です。
:::

::: solution exr:zrel-transitive-union
$z \in y \in x$ が $z \in x$ を意味する場合、セット $x$ は推移的です。これは、$\bigcup x$ の各要素が $x$ にあることを示しているため、条件 $\bigcup x \subseteq x$ になります。また、各 $y \in x$ は $x$ のサブセットであるため、条件 $x \subseteq \mathcal{P}(x)$ になります。

$x$ を推移的とします。 $S(x) = x \cup \{x\}$ の要素 $y$ は、$x$ 内にあるか、$x$ と同等です。最初のケースでは $y \subseteq x \subseteq S(x)$、2 番目のケースでは $y = x \subseteq S(x)$。したがって、$S(x)$ は推移的です。次に $y \in \mathcal{P}(x)$ と $z \in y$ をみましょう。次に、$z \in x$、つまり $x$ は推移的であるため $z \subseteq x$、そして $z \in \mathcal{P}(x)$ です。したがって、$\mathcal{P}(x)$ は推移的です。

セット $T = \{n \in \omega : n \text{ is transitive}\}$ には $0 = \emptyset$ が含まれ、$n$ が含まれる場合は $S(n)$ が含まれます。つまり、$T = \omega$ by @thm:zrel-omega-induction。
:::

::: solution exr:zrel-no-self-member-nat
$A = \{n \in \omega : n \notin n\}$ にしましょう。次に、$0 = \emptyset$ には要素がないため、$0 \in A$ になります。 $n \in A$ とし、$S(n) \in S(n) = n \cup \{n\}$ とする。次に$S(n) = n$または$S(n) \in n$。 $S(n) = n$の場合は$n \in S(n) = n$。 $S(n) \in n$ の場合、$n$ は推移的であるため、$S(n) \subseteq n$ となり、$n \in S(n)$ は $n \in n$ になります。どちらの場合も $n \in A$ と矛盾します。つまり、$S(n) \in A$、および$A = \omega$です。

それぞれの自然が推移的であることの証明は、@exr:zrel-transitive-union のステップによる帰納法です。ファンデーションは使いません。
:::

::: solution exr:zrel-codes
1. $0$～$4$のコードは、$0$、$1$、$3$、$11$、$2059$となります。 $5$のコードは$2059 + 2^{2059}$です。 $2059 \log_{10} 2 \approx 619.8$ 以降、10 進数は $620$ になります。
2. $a \ne b$の場合、$(a, b)$のコードは$2^{2^{c(a)}} + 2^{2^{c(a)} + 2^{c(b)}}$、$(a, a)$のコードは$2^{2^{c(a)}}$となります。したがって、コードは次のようになります。 $(0, 0)$: $2^1 = 2$; $(0, 1)$: $2^1 + 2^3 = 10$; $(1, 0)$: $2^2 + 2^3 = 12$; $(1, 1)$: $2^2 = 4$; $(0, 2)$: $2^1 + 2^9 = 514$。
3. $c(2) = 3$と$c(3) = 11$。したがって、$\{2\}$ にはコード $2^3 = 8$ があり、$\{2, 3\}$ にはコード $2^3 + 2^{11} = 2056$ があります。このペアのコードは $2^8 + 2^{2056}$ です。 $2056 \log_{10} 2 \approx 618.9$ 以降、10 進数は $619$ になります。
:::

::: solution exr:zrel-recursion-proof
1. $k = 0$ の場合、ドメインは $S(0) = \{0\}$ であり、唯一の近似値は $f_0 = \{(0, a)\}$ です。ここで、$f_k$ をドメイン $S(k)$ の唯一の近似とし、$h = f_k \cup \{(S(k), g(f_k(k)))\}$ とします。 $S(k) \notin S(k)$ 以降、$h$ はドメイン $S(S(k))$ を持つ関数です。 $j \in k$ ではルールを満たしており、$f_k$ と一致し、$j = k$ ではその定義に従っています。したがって、$h$ は近似値です。 $h'$ がドメイン $S(S(k))$ の別の近似である場合、$h' \restriction S(k)$ はドメイン $S(k)$ の近似です。つまり、$h' \restriction S(k) = f_k$、および$h'(S(k)) = g(h'(k)) = g(f_k(k))$です。つまり$h' = h$。
2. $h$ と $h'$ に、$j \le k$ を持つドメイン $S(j)$ と $S(k)$ を持たせます。次に、@prop:zrel-order-membershipによる$S(j) \subseteq S(k)$。制限 $h' \restriction S(j)$ はドメイン $S(j)$ での近似値であるため、パート 1 によると $h$ になります。つまり、$h \subseteq h'$ になります。
3. 各近似は $\omega \times X$ のサブセットであるため、分離すると $H = \{h \in \mathcal{P}(\omega \times X) : h \text{ is an approximation}\}$ が得られます。 $f = \bigcup H$にしましょう。 $(n, y)$ と $(n, y')$ が $f$ にある場合、それらは 2 つの近似から得られ、これらはパート 2 の $n$ で一致します。したがって、$f$ は関数です。 $n$ は $f_n$ のドメイン内にあるため、そのドメインは $\omega$ です。ルールには、$f(0) = f_0(0) = a$ および $f(S(n)) = f_{S(n)}(S(n)) = g(f_{S(n)}(n)) = g(f(n))$ が適用されます。 $f'$ も 2 つのルールを満たす場合、集合 $\{n \in \omega : f(n) = f'(n)\}$ は帰納的であるため、$f' = f$ になります。
:::

::: solution exr:zrel-subset-member
$m \subsetneq n$ にしましょう。注文は合計なので、$m < n$、$m = n$、または $n < m$ になります。 $m = n$の場合は除きます。 $n < m$ の場合、$n \in m$ × @prop:zrel-order-membership、つまり $n \in m \subseteq n$ と $n \in n$。これは @thm:zfc-no-self-member と矛盾します。つまり、$m < n$、および$m \in n$ by @prop:zrel-order-membershipです。
:::

::: solution exr:zrel-transitive-subsets
1. $m \in n \in \omega$ にしましょう。 $\omega$は推移的(@prop:zrel-nat-transitive)なので、$m \in \omega$。
2. $X \ne \omega$ にしましょう。この場合、$\omega \setminus X$ は空ではなく、@prop:zrel-omega-well-ordered による最小要素 $n$ を持ちます。 $m \in n$ の場合は $m < n$、つまり $n$ の選択により $m \in X$ になります。つまり$n \subseteq X$。では、$m \in X$ にしましょう。次に、$n \notin X$以来、$m \ne n$です。 $n < m$ の場合、$X$ は推移的であり、$n \in X$ は false であるため、$n \in m \subseteq X$ になります。つまり、$m < n$と$m \in n$です。つまり、$X \subseteq n$、および$X = n$です。
3. それぞれの自然な $n$ は推移的であり、$\omega$ は推移的であるため、$n \subseteq \omega$ も推移的です。 $n \in \omega$と$n \notin n$以来、$n \ne \omega$も。逆に、パート 2 は、$x \ne \omega$ を含む推移集合 $x \subseteq \omega$ が $\omega$ にあることを示しています。
:::

::: solution exr:zrel-finite-sequences
1. $f \colon n \to \omega$を$n \in \omega$にしましょう。次に、$n \subseteq \omega$、つまり $f \subseteq n \times \omega \subseteq \omega \times \omega$ です。 「$f$は$n \in \omega$から$\omega$への関数です」はパラメータ$\omega$を持つ式です。したがって、分離すると $\omega^{<\omega} = \{f \in \mathcal{P}(\omega \times \omega) : \exists n \in \omega \; f \text{ is a function from } n \text{ to } \omega\}$ になります。
2. 各 $n \in \omega$ には、@prop:zrel-functions-set による $y = \omega^n$ のセットが 1 つだけ存在します。置換するとセット $\{\omega^n : n \in \omega\}$ が得られ、結合すると $\omega^{<\omega} = \bigcup \{\omega^n : n \in \omega\}$ が得られます。
3. ドメイン $n$ は $2$ のサブセットであるため、$n$ は $0$、$1$、または $2$ となり、値は $2$ になります。 7 つのシーケンスがあります: $\emptyset$; $\{(0, 0)\}$ および $\{(0, 1)\}$; $i, j \in 2$ の 4 つの選択肢の場合は $\{(0, i), (1, j)\}$。
:::

::: solution exr:zrel-kuratowski-order
1. $x$ ではなく $x$ を含むメンバーがないため、$x < x$ は false になります。異なる $x$ と $y$ は (b) で比較できます。推移性については、$y \in Y$ および $x \notin Y$ を持つメンバー $Y$ による $x < y$ と、$z \in Z$ および $y \notin Z$ を持つメンバー $Z$ による $y < z$ とします。 (a) により、$Y \subseteq Z$ または $Z \subseteq Y$。 $y \in Y \setminus Z$ 以降、最初のケースは不可能です。ということで$Z \subseteq Y$。次に、$x \notin Z$、$z \in Z$、つまり $x < z$ です。
2. $F_x = \{y \in M : x \le y\}$ にしましょう。 $x \le x'$ の場合、$F_{x'} \subseteq F_x$ となるため、任意の 2 つの最後のセグメントは比較可能です (a)。 $x < y$ の場合、$F_y$ には $x$ ではなく $y$ が含まれます。これにより (b) が得られ、新しい順序で $x < y$ が表示されます。逆に、$F_z$ には $x$ ではなく、$y$ が含まれるようにします。次に、$z \le y$、$z \le x$ は false なので、注文は合計であるため、$x < z$ になります。ということで$x < z \le y$。
3. $\{\{a, b\}, \{a\}\} = \{\{a\}, \{a, b\}\} = (a, b)$。 $a < b$ の場合、最初のセグメントは $\{y : y \le a\} = \{a\}$ と $\{y : y \le b\} = \{a, b\}$ です。
:::

::: solution exr:zrel-dedekind-chains
1. マップ $s$ は単射的であり、$0 \notin s[\omega]$ は @thm:zrel-omega-peano によって作成されます。 $0$ を含むチェーンは、$0 \in K$ および $s[K] \subseteq K$ を含むセット $K \subseteq \omega$ であり、$\omega$ の帰納的サブセットです。 @def:zrel-omega により、各帰納集合には $\omega$ が含まれるため、$K = \omega$ になります。つまり、$\{0\}$のチェーンは$\omega$になります。 $\omega$ の定義はすべての帰納集合の交差を取得しますが、Dedekind は 1 つの指定された集合内の連鎖と交差します。
2. $\varphi \colon S \to S$ を単射法とし、$e \in S \setminus \varphi[S]$ とします。 $N$ を $S$ の $\{e\}$ のチェーンとします。チェーンの交差部分はチェーンなので、$\varphi[N] \subseteq N$、$N$に限定された$\varphi$は$e \notin \varphi[N]$と単射になります。 $e \in K$ を含むチェーン $K \subseteq N$ は、$S$ のチェーンであるため、$N \subseteq K$ になります。つまり、$N$ は $N$ における $\{e\}$ のチェーンであり、$N$ はデデキント システムです。逆に、$N \subseteq S$ を $\varphi$ と $e$ からなるデデキント系とする。 $\psi$ を $N$ 上の $\varphi$ とし、$S \setminus N$ 上の ID とします。次に、$\psi$ は単射的で、$e \notin \psi[S]$ です。つまり、$S$はデデキント無限です。
3. ZF にはすべての集合の集合 (@thm:zfc-no-universal-set) は存在せず、$\in$ と $=$ には「思考の対象になり得る」という公式はありません。無限の公理が引数の代わりになります。帰納集合が存在することを示しています。
:::
