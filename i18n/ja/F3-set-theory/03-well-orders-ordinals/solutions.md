---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:wo-well-orders
1. セット $\{1 - \tfrac{1}{n} : n \ge 1\} = \{0, \tfrac{1}{2}, \tfrac{2}{3}, \tfrac{3}{4}, \dots\}$ は順序が良く、$n \mapsto 1 - \tfrac{1}{n}$ が増加しているため、セットは $\mathbb{N} \setminus \{0\}$ のコピーです。集合 $\{\tfrac{1}{n} : n \ge 1\} = \{1, \tfrac{1}{2}, \tfrac{1}{3}, \dots\}$ はそうではありません。集合全体に最小要素がありません。
2. $(0, 5)$ の直接の後継は $(0, 6)$ です。直前の先行要素がない要素は、最小の要素である $(0, 0)$ と、その下に最初のコピー全体を持つ $(1, 0)$ です。
3. ラウンド 1 では、要素 $2$ が最小です: $2 \mathrel{R} 0$ および $2 \mathrel{R} 1$。2 に関連する要素はありません。次に、$0$ が $\{0, 1\}$ の中で最小で、次に $1$ です。リストは $2, 0, 1$ なので、$R$ が適切な順序です。
:::

::: answer chk:wo-segments
1. $\varnothing$、$\{0\}$、$\{0, 1\}$、$\{0, 1, 2\}$の4つがあります。最初の 3 つは、$W_0$、$W_1$、および $W_2$ です。最後は全体の順序ですが、これは適切ではありません。
2. いいえ。マップは $\mathbb{N}$ から $\{1, 2, 3, \dots\}$ への同型写像ですが、$0$ が省略されているため、初期セグメントではありません。これは命題と一致し、その一般形式はセグメント $W_a$ へのマッピングのみを禁止します。
3. $\infty$ の下のセグメントは $\mathbb{N}$ です。順序全体には最大の要素があり、$\mathbb{N}$ には何もないため、順序全体と同型ではありません。
:::

::: answer chk:wo-comparison
1. ケース 2. マッチングは $n \mapsto (0, n)$ と $\infty \mapsto (1, 0)$ で、$A$ は $b = (1, 1)$ の下の $B$ のセグメントと同型です。
2. ステップ 2: $a \in D$ および $a' < a$ の場合、$A_a$ の $B_{f(a)}$ への同型は、$B$ のセグメントへの $A_{a'}$ の同型、つまり $a' \in D$ に制限されます。
3. リストは $2, 0, 1$ と $1, 3, 0, 2$ です。一致するのは $f(2) = 1$、$f(0) = 3$、$f(1) = 0$ です。 $3 < 4$ の場合、答えは $A \cong B_2$、$B$ のセグメント $\{1, 3, 0\}$ です。
:::

::: answer chk:wo-ordinals
1. $2 \in 3$ と $2$ が欠落しているため、$\{0, 1, 3\}$ は存在しません。 $\{0, 1, 2, 3\} = 4$ は順序数です。 $\{0, \{0\}, \{\{0\}\}\}$ は推移集合ですが、$0$ と $\{\{0\}\}$ は $\in$ では比較できないため、順序数ではありません。 $\omega \setminus \{0\}$ は、$0 \in 1$ のように推移的ではありません。
2. $\sup \{1, 4\} = 4$、$\sup \omega = \bigcup \omega = \omega$、$\sup(\omega + 1) = \omega$。
3. 集合 $\alpha \cap \beta$ は順序数の集合であり、推移集合の共通部分として推移的です。つまり、@prop:wo-sup による順序数です。 @prop:wo-ordinal-trichotomy、$\alpha \subseteq \beta$、または $\beta \subseteq \alpha$ なので、$\alpha \cap \beta$ は 2 つのうちの小さい方になります。
:::

::: answer chk:wo-order-types
1. タイプは $4$ および $\omega + 1$ です。 $\{-n : n \in \mathbb{N}\}$ セットは順序が整っていないため、順序タイプがありません。
2. セグメントは $\{0\} \times \mathbb{N}$ で、その後に $(1, 0)$、$(1, 1)$、$(1, 2)$ が続きます。タイプは$\omega + 3$です。
3. 値 $F(a)$ は順序数であり、事前に指定されたセットには含まれません。値を切り出すためのすべての順序数のセットはありません。置換では、セット $D$ 上の $F$ の値をセットに収集します。
:::

::: answer chk:wo-burali-forti
1. $\omega + 3$ は $\omega + 2$ の後継です。 $\omega \cdot 2$が限界です。 $0$ はそのどちらでもありません。
2. $\sup S = \bigcup S = \omega \cdot 2$。これは各 $\omega + n$ の上にあり、$S$ にはありません。任意の順序数 $\ge \omega \cdot 2$ も機能します。
3. 集合 $\Omega$ から $\mathrm{On} = \{x \in \Omega : x \text{ is an ordinal}\}$ を形成するステップ。
:::

::: answer chk:wo-countable
1. $f(3) = 0$。 $a_1 = 0$ の場合、$U = \{0\}$ のみが空でないため、$f(0) = -1$ になります。 $a_2 = 1$、$L = \{-1\}$、$U = \{0\}$の場合は$f(1) = -\tfrac{1}{2}$。 $a_3 = 4$、$L = \{0, -1, -\tfrac{1}{2}\}$、$U$ の場合は空であるため、$f(4) = 1$ になります。 $a_4 = 2$、$L = \{-1, -\tfrac{1}{2}\}$、$U = \{0, 1\}$の場合、つまり$f(2) = -\tfrac{1}{4}$。
2. ポイント $(2, 1)$ は、$\tfrac{3}{4} + (1 - 2^{-1}) \cdot \tfrac{1}{8} = \tfrac{13}{16}$ にある $I_2 = [\tfrac{3}{4}, \tfrac{7}{8})$ のコピーのポイント 1 です。
3. はい: $\omega + 5$ は可算であるため、$\omega_1$ になります。はい: $\omega_1 + 1 = \omega_1 \cup \{\omega_1\}$。
:::

## 演習

::: solution exr:wo-which-orders
1. はい、$\mathbb{N}$ のサブセットです。そのタイプは$\omega$です。
2. はい: $-1 < -\tfrac{1}{2} < -\tfrac{1}{3} < \dots$、$\omega$ のコピー。
3. はい、$\omega \cdot 2$ タイプです。空ではないサブセットには最小偶数要素があり、偶数要素がない場合は最小奇数要素があります。
4. はい。各ペアの下には有限の数のペアしかないため、空ではない各サブセットには最小の要素が含まれます。つまり、1 つの要素を取り出し、その下にある有限の数のペアを調べます。タイプは$\omega$です。
5. はい。これは、$\omega$ 型の新しい方法でリストされた $\mathbb{N}$ です。各要素の前に有限個の要素があります。
6. いいえ。$\mathrm{a}^{k+1}\mathrm{b}$ は $\mathrm{a}^k\mathrm{b}$ の前にあるため、セット $\{\mathrm{b}, \mathrm{ab}, \mathrm{aab}, \dots\}$ には最小要素がありません。
:::

::: solution exr:wo-finite-types
1. タイプは、$3$、$4$ (順序は $\varnothing, \{1\}, \{2\}, \{1, 2\}$)、$0$ です。
2. $n \ge 1$ および $0 \mapsto \omega$ に対して $n \mapsto n - 1$ をマップします。これは $\omega \cup \{\omega\}$ への全単射であり、増加しています。正の数の順序を維持し、最大の要素である $0$ を最大の要素 $\omega$ に送信します。
3. パート 2 の順序には最も大きな要素があり、通常の順序には何もありません。
:::

::: solution exr:wo-successor-limit
1. $4$の後継品。
2. 限界。
3. $\omega$の後継品。
4. 限界。
5. $\omega \cdot 2$の後継品。
6. 限界。
7. $\sup \{2, 4, 6\} = 6$、$5$の後継品。 $\sup \{2n : n \in \omega\} = \omega$、限界です。
:::

::: solution exr:wo-segments-small
1. 初期セグメントは $\varnothing$、それぞれ $n = \{0, \dots, n - 1\}$、$\omega$、$\omega + 1$ です。 $\omega + 1$ 以外はすべて適切です。 @prop:wo-segments-are-wa によって、それぞれの適切なものは、点の下のセグメントです: $n = (\omega + 1)_n$ および $\omega = (\omega + 1)_\omega$。
2. $(i, m) < (0, n)$ の場合、$i = 0$ となるため、セットは下向きに閉じられます。 $(1, 0)$ より下のセグメントです。
3. $y$ がユニオンにあり、$x < y$ がある場合、$y$ はセグメントの 1 つにあるため、$x$ も同様です。 $y$ が交差点にあり、$x < y$ がある場合、$x$ は各セグメントにあります。
:::

::: solution exr:wo-increasing
$f(x) < x$ の場合、$f$ が増加するため、$f(f(x)) < f(x)$ となり、帰納法により、$n$ ごとに $f^{n+1}(x) < f^n(x)$ になります。したがって、$x > f(x) > f(f(x)) > \dots$ は無限降順シーケンスであり、@prop:wo-basic-facts のパート 4 で禁止されています。 $[0, 1]$ の合理性では、マップ $f(x) = x / 2$ は増加し、$f(\tfrac{1}{2}) = \tfrac{1}{4} < \tfrac{1}{2}$ になります。
:::

::: solution exr:wo-iso-unique
$a$を$f(a) \ne g(a)$の最小要素とし、$f(a) < g(a)$とします。 $f(a) = g(c)$ と仮定します。 $c < a$ の場合、$g(c) = f(c)$、つまり $f(c) = f(a)$ と $c = a$ になりますが、これは false です。 $c = a$ の場合は $f(a) = g(a)$ ですが、これは false です。 $c > a$ の場合は $g(c) > g(a) > f(a)$ ですが、これは false です。つまり、$f(a)$は$g$の画像にはありませんが、$g$は$B$上にあります。ということで$f = g$。
:::

::: solution exr:wo-lex-not-iso
1. $\omega \times 2$ の順序は $(0, 0) < (0, 1) < (1, 0) < (1, 1) < \dots$ で、$(n, i) \mapsto 2n + i$ は $\omega$ の同型写像です。
2. $2 \times \omega$ では、要素 $(1, 0)$ の下に無限に多くの要素があります。 $\omega$ では、各要素の下に有限の数があり、同型写像により $x$ の下のセットがそのイメージの下のセットにマッピングされます。したがって、順序は同型ではありません。 $2 \times \omega$のタイプは$\omega \cdot 2$です。
3. 1 つ目は $\omega$ タイプの 1 行です。 2 番目は、@fig:wo-opening の 3 番目の行のように、2 つの行が交互に並んでいます。
:::

::: solution exr:wo-transitive-ordinals
1. $\{0, 1, 2, \omega\}$ は、$3 \in \omega$ のように推移的ではありません。 $\omega + 1 = \omega \cup \{\omega\}$ はそのサブセットであるため、集合 $\omega \cup \{\omega, \omega + 1\}$ は推移的であり、順序数、つまり $\omega + 2$ です。 3 番目のセットは推移的ではありません。$3 \in 4$ と $3$ がありません。
2. どちらも順序数のセットです。 $y \in x \in \alpha \cap \beta$ の場合は、$y \in \alpha$ と $y \in \beta$。 $y \in x \in \alpha \cup \beta$ の場合、$y$ は $\alpha$ または $\beta$ にあります。したがって、両方のセットは推移的であり、両方とも @prop:wo-sup による順序数です。
3. 集合 $\{0, 1, \{1\}\}$ は推移的であり、$0$ と $\{1\}$ は $\in$ によって比較できません。
:::

::: solution exr:wo-descending
$S \subseteq L$ が空ではなく、最小要素がないとします。次に、各 $x \in S$ には、$y < x$ を含むいくつかの $y \in S$ があります。比較すると、その下に $S$ が何もない要素が最小になります。原則として $g$ を取得し、$x_0 \in S$ を取得し、$n$ の再帰によって $x_{n+1} = g(x_n)$ を入力します。次に $x_0 > x_1 > x_2 > \dots$ ですが、これは除外されます。したがって、$L$ は適切な順序です。
:::

::: solution exr:wo-compute-type
1. $x = 0, \dots, 4$ の値 $3x \bmod 5$ は $0, 3, 1, 4, 2$ です。リストは $0, 2, 4, 1, 3$ で、これらの要素の下のセグメントのタイプは $0, 1, 2, 3, 4$ です。
2. 現在は $4 \mathrel{R} 0$ と $0 \mathrel{R} 4$ です。ラウンド 1 では、最小の要素はありません。$0$ は $4 \mathrel{R} 0$ であるため失敗し、他の各要素は $0$ に関連していないため失敗します。ただし、$2$ に関連していない $4$ は除きます。
3. リストは $0, 2, 4, 1, 3$ と $2, 0, 1$ です。一致するのは $0 \mapsto 2$、$2 \mapsto 0$、$4 \mapsto 1$ で、2 番目の注文が先になくなります。したがって、ケースは $+1$ です。2 番目の順序は、最初の順序、つまり $1$ の下のセグメントのセグメント $\{0, 2, 4\}$ と同型です。
:::

::: solution exr:wo-comparison
1. 集合 $\gamma = \alpha \cap \beta$ は、@exr:wo-transitive-ordinals による順序数です。 $\gamma \ne \alpha$ と仮定し、$\delta$ を $\alpha \setminus \gamma$ の最小要素とします。 $\varepsilon \in \delta$ の場合は、$\varepsilon \in \alpha$、$\delta$ の選択により $\varepsilon \in \gamma$ になります。 $\varepsilon \in \gamma$ の場合、$\varepsilon$ と $\delta$ は $\alpha$ の要素であるため、比較できます。 $\gamma$ は推移的であるため、$\varepsilon = \delta$ と $\delta \in \varepsilon$ は、$\delta$ を $\gamma$ に置きます。つまり$\varepsilon \in \delta$。したがって、$\gamma = \delta \in \alpha$。同様に、$\gamma \ne \beta$ は $\gamma \in \beta$ を与えます。両方が保持される場合は、$\gamma \in \alpha \cap \beta = \gamma$ になりますが、これは false です。つまり、$\gamma = \alpha$、つまり $\alpha \subseteq \beta$ または $\gamma = \beta$ です。 @prop:wo-ordinal-trichotomy の証明の 2 番目の部分では、これにより三分法が得られます。
2. @prop:wo-ordinal-elements は定義のみを使用します。 @prop:wo-sup と @thm:wo-ordinal-type は、順序数の比較可能性 (@prop:wo-ordinal-trichotomy) と @sec:wo-segments の事実を使用します。
3. $A \cong \alpha$ と $B \cong \beta$ を @thm:wo-ordinal-type にします。 $\alpha = \beta$の場合は$A \cong B$。 $\alpha \in \beta$ の場合は、$\alpha = \beta_\alpha$、そして $\beta$ の $B$ への同型は、それをセグメント $B_b$ にマッピングするため、$A \cong B_b$ になります。 $\beta \in \alpha$のケースも同様です。
:::

::: solution exr:wo-embed-in-q
$f_0 = \varnothing$ を使用して、$A$ と $B$ の有限サブセット間で有限増加全単射 $f_0 \subseteq f_1 \subseteq \dots$ を構築します。ステップ $2k + 1$ で、$a$ を、$f_{2k}$ のドメインにない $A$ のリストの最初の要素とする。 $a$ より下のドメインの要素は有限集合 $L \subseteq B$ に移動し、$a$ より上の要素は有限集合 $U$ に移動します。$L$ は $U$ の下にあります。 $B$ は密で終点がないため、$L$ の上と $U$ の下に $b \in B$ があります。 $B$ のリスト内の最初の $b$ を取得し、$(a, b)$ を追加します。ステップ $2k + 2$ は、$B$ から $A$ まで同じことを行います。 $f_n$ の結合は増加しており、奇数ステップですべての $A$ に定義され、偶数ステップで $B$ に定義されます。次数 $\mathbb{Q}$ と $\mathbb{Q} \cap (0, 1)$ はどちらも可算で密であり、端点がないため、同型です。
:::

::: solution exr:wo-bounded
1. 順序数 $\sup S + 1$ は $S$ にないため、セット $(\sup S + 2) \setminus S$ は空ではありません。その最小要素 $\mu$ は $S$ にありません。順序数 $\gamma < \mu$ は $\sup S + 2$ にあり、したがって $S$ にあります。したがって、$\mu$ は、$S$ にない最小順順序数です。
2. セットは推移的です。$\beta \in \alpha \in S$ の場合は $\beta < \alpha$、つまり $\beta \in S$ です。 @prop:wo-supによる順序数です。
3. $\gamma$ を、$\alpha + 1$ の後に $\mathbb{N}$ のコピーが続くタイプとします。この順序には最大の要素がないため、$\gamma$ は @prop:wo-three-kinds による制限となります。順序 $\alpha + 1$ は適切な初期セグメントなので、$\alpha + 1 < \gamma$ by @thm:wo-comparison です。制限がセット $L$ を形成する場合、$\sup L$ を超える制限は $L$ および $\sup L$ を超えます。
4. 後継者がセットを形成した場合、そのセットには $\alpha$ ごとに $\alpha + 1 > \alpha$ が含まれるため、@prop:wo-bounded に対して上限はなくなります。
:::

::: solution exr:wo-real-countable
$\mathbb{Q}$ のリスト $r_0, r_1, \dots$ を修正し、$q_x$ を $x$ と $x'$ の間のリストの最初の有理数とします。 $W$で$x < y$なら$x' \le y$、つまり$q_x < x' \le y < q_y$。したがって、$x \mapsto q_x$ は、$W$ からその最大の要素 (存在する場合) を差し引いたものに対して単射的であり、$W$ は可算です。順序数の $\omega_1$ は数えられないため、$\mathbb{R}$ のサブセットのタイプではありません。
:::

::: solution exr:wo-order-preserving-type
$\operatorname{type}(A) > \operatorname{type}(B)$ の場合、@thm:wo-comparison により、ある $a \in A$ に対して同型 $h : B \to A_a$ が存在します。次に、$h \circ f : A \to A$ は、@prop:wo-no-segment-iso に対して $A_a$ の値とともに増加しています。 $\alpha$ のサブセット $X$ では、包含マップが増加しているため、$\operatorname{type}(X) \le \alpha$ になります。
:::

::: solution exr:wo-burali-forti-paper
概要です。 Burali-Forti は、彼が完全に順序付けられたクラスと呼んだものを使用しました。これは、彼がカントールの適切に順序付けられた集合であると考えた概念であり、実際には [@moore1981] とは異なります。彼は、これらのクラスの順序タイプはすべて比較できるわけではないため、@prop:wo-ordinal-trichotomy の類似物は失敗すると主張しました。彼の目的は型に関する定理であり、逆説ではありませんでした。後の読者は、比較可能性が成立するカントールの秩序に彼の議論を適用し、素朴な集合論に矛盾を与えました。ムーアとガルシアディエゴはこの意味の変化をたどります。 ZFC では、引数は @thm:wo-burali-forti を証明します。順序数は集合を形成しません。
:::

::: solution exr:wo-von-neumann-paper
概要です。フォン ノイマンの順序数は、各要素が [@vonneumann1923] よりも前の要素のセットである順序の整ったセットです。これは @prop:wo-ordinal-elements のパート 1 であり、各順序数はより小さい順序数のセットになります。整然とした各集合は順順序数と同型であるという定理は、@thm:wo-ordinal-type です。その証明では、セグメント $W_a$ の順序数を 1 つのセットに収集する必要があり、それらすべてを含む事前に与えられたセットはありません。したがって、@sec:wo-order-typesが説明しているように、分離するだけでは十分ではなく、何らかの形で交換する必要があります。
:::
