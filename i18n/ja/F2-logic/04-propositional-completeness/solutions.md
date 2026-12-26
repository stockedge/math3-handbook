---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:psc-soundness
1. $v(p) = 1$、$v(q) = 0$。次に、$p \vee q$ は値 $1$ を持ち、$p \wedge q$ は値 $0$ を持ちます。
2. ${\bot}\mathrm{E}$ と RAA のケース。どちらの場合でも、結論は、$v$ の下で真である前提 $\bot$ から導かれ、証明は $\overline{v}(\bot) = 0$ でこれを除外します。
3. $\overline{w}(p \vee \neg p) = \max(\tfrac{1}{2}, 0) = \tfrac{1}{2}$、つまり、$\neg (p \vee \neg p)$ の値は $0$ であり、$\neg \neg (p \vee \neg p)$ の値は $1$ です。これは一致します。式は直観的に導出可能であり、@prop:psc-peirce-not-intuitionistic は、そのような式の値が $1$ であると述べています。
:::

::: answer chk:psc-consistent
1. いいえ。$p$ と $p \to q$ から、${\to}\mathrm{E}$ は $q$ になります。 $q \to r$ を使用すると、$r$ になります。 $\neg r$ を使用すると、$\bot$ になります。
2. 両方が矛盾する場合は、@prop:psc-consistent-iff のパート 3 によって $\Gamma \vdash \neg \varphi$ が、パート 2 によって $\Gamma \vdash \varphi$ になります。次に、${\to}\mathrm{E}$ は、$\Gamma$ の一貫性に対して、$\Gamma \vdash \bot$ を与えます。
3. $\{p_0, \ p_0 \to p_1, \ p_1 \to p_2, \ p_2 \to p_3\}$、${\to}\mathrm{E}$の3ステップ。
:::

::: answer chk:psc-maximal
1. $p \to q \notin \Gamma$、パート 6、$p \in \Gamma$ および $q \notin \Gamma$ 以降。 $q \to p \in \Gamma$、$q \notin \Gamma$以来。パート 3 では $\neg q \in \Gamma$、パート 4 では $p \wedge \neg q \in \Gamma$。
2. いいえ。$i$ ごとに $p_i$ または $\neg p_i$ が含まれるため、メンバーの数は無限に多くなります。
3. 手順6以降のセットは$\{p \vee q, \neg p, q, r\}$で、$q \wedge r$であれば$p = 0$、$q = r = 1$で満たされます。したがって、$q \wedge r$ が追加されます。
:::

::: answer chk:psc-completeness
1. はい。真理の補題によって $\overline{v}(r) = 1$ となるため、$\overline{v}((p \to q) \vee r) = 1$、そして真理の補題によって再び式が $\Gamma^*$ になります。
2. パート 6。その証明には ${\to}\mathrm{I}$、${\to}\mathrm{E}$、${\bot}\mathrm{E}$ が使用され、パート 3 では @prop:pnd-move-assumption が使用されました。
3. $p \to (q \to p)$ はトートロジーなので導出可能です。 $(p \to q) \to p$ は $p = 0$ に値 $0$ を持っているため、そうではありません。
:::

::: answer chk:psc-compactness
1. 両方ともそうです。 $p_0 = 0$、$p_1 = 1$、$p_n = 0$ を $n \geq 2$ にします。次に、$p_1 \to \neg p_2$ が成立し、$p_n = 0$ 以降、$p_n \to \neg p_{n + 1}$ と $n \geq 2$ が成立します。
2. いいえ、$\{p, \neg p\}$ は満たされませんが、その式はそれぞれ満たされます。コンパクト性により、有限の満たされないサブセットが得られ、これには複数の式が含まれる場合があります。
3. パート 1 では、@prop:psc-consistent-iff のパート 4 を介して、パート 2 では直接。どちらも @prop:pnd-finite-assumptions にあります。
:::

::: answer chk:psc-konig
1. はい: 文字列の最初のセグメントには、文字列と同じ数のシンボル $1$ が含まれます。最大 2 つのシンボル $1$ を持つ各シーケンスは無限パスです (例: $0, 0, 0, \dots$)。
2. 検索はノード $0$ に戻り、$01$ にアクセスします。
3. 変数 $p_{i, c}$ は $p_0, p_1, \dots$ に名前変更する必要があります。第 1 章には数え切れないほど多くの変数があります。 @sec:psc-zorn は条件を削除します。
:::

## 演習

::: solution exr:psc-not-derivable
いずれの場合も、カウンターモデルは仮定を満たし、結論に値 $0$ を与えるため、健全性には導出が含まれません。

1. $p = 0$、$q = 1$: $p \to q = 1$、$\neg p = 1$、$\neg q = 0$。
2. $p = 0$、$q = 1$: $p \to q = 1$、$q \to p = 0$。
3. $p = 1$、$q = 0$: $\neg (p \wedge q) = 1$、$\neg p = 0$。
4. $p = 0$、$q = 1$、$r = 0$: $p \vee q = 1$、$p \to r = 1$、$r = 0$。
:::

::: solution exr:psc-consistent-sets
1. 一貫性がありません。 $p \vee q$ の ${\vee}\mathrm{E}$: $[p]^1$ の場合、${\to}\mathrm{E}$ と $\neg p$ は $\bot$ になります。 $[q]^2$ の場合、${\to}\mathrm{E}$ と $\neg q$ は $\bot$ になります。
2. 一貫性がありません。 $p \vee q$ の ${\vee}\mathrm{E}$: $[p]^1$ から、$p \to q$ を使用した ${\to}\mathrm{E}$ は $q$ となり、$\neg q$ を使用した場合は $\bot$ になります。 $[q]^2$、${\to}\mathrm{E}$ と $\neg q$ から $\bot$ が得られます。
3. 一貫性: 偶数 $n$ の場合は $p_n = 1$、奇数 $n$ の場合は $p_n = 0$。
4. 一貫性: $n \geq 1$ の場合は $p_0 = 1$ および $p_n = 0$。この場合、$p_0 \to \neg p_1$ が成り立ち、他の意味には誤った前提が含まれます。
:::

::: solution exr:psc-maximal-basic
1. トートロジー $\tau$ は、@cor:psc-strong-completeness によって $\vdash \tau$ を満たします。したがって、@prop:psc-maximal-properties のパート 1 によって $\Gamma \vdash \tau$ および $\tau \in \Gamma$ が満たされます。
2. パート 3 では $\varphi \notin \Gamma$、パート 5 では $\psi \in \Gamma$ となります。
3. $\neg (\varphi \wedge \psi) \in \Gamma$ $\varphi \wedge \psi \notin \Gamma$ の場合のみ (パート 3)、$\varphi \notin \Gamma$ または $\psi \notin \Gamma$ (パート 4) の場合のみ、$\neg \varphi \in \Gamma$ または $\neg \psi \in \Gamma$ の場合のみ (パート 3)。
4. $\Gamma \setminus \{\varphi\}$ は、$\Gamma$ のサブセットとして一貫性があります。 $\varphi$ は含まれておらず、$\varphi$ を追加すると $\Gamma$ となり、一貫性があります。したがって、最大値ではありません。
:::

::: solution exr:psc-completeness-converse
1. $\Gamma$ が一貫しているものとし、それを満たす代入がないものとします。次に、$\Gamma \models \bot$ です。これは、$\Gamma$ を満たす割り当ての条件が、割り当てがない場合にも当てはまります。仮説 $\Gamma \vdash \bot$ によると、これは誤りです。
2. $\Gamma \vdash \bot$ の場合、任意の $\varphi$ を取得します。${\bot}\mathrm{E}$ は $\varphi$ と $\neg \varphi$ を与えます。逆に、$\neg \varphi = \varphi \to \bot$ および $\varphi$ 上の ${\to}\mathrm{E}$ は $\bot$ になります。
3. $\Gamma$ が矛盾する場合、${\bot}\mathrm{E}$ は $\varphi \wedge \neg \varphi$ を返します。 $\Gamma \vdash \varphi \wedge \neg \varphi$ の場合、${\wedge}\mathrm{E}$ とパート 2 は $\Gamma \vdash \bot$ になります。
:::

::: solution exr:psc-iff-case
1. @prop:psc-maximal-properties、$\varphi \leftrightarrow \psi \in \Gamma$ のパート 4 ($\varphi \to \psi \in \Gamma$ および $\psi \to \varphi \in \Gamma$ の場合に限り)。パート 6 では、これは ($\varphi \notin \Gamma$ または $\psi \in \Gamma$) および ($\psi \notin \Gamma$ または $\varphi \in \Gamma$) の場合にのみ成立します。つまり、両方が $\Gamma$ に存在するか、どちらにも存在しない場合です。
2. $\overline{v}(\varphi) = \overline{v}(\psi)$ の場合に限り、$\overline{v}(\varphi \leftrightarrow \psi) = 1$。帰納法の仮説によれば、これは、$\varphi$、$\psi$ の両方が $\Gamma$ に存在するか、どちらも存在しない場合にのみ成立し、パート 1 では、$\varphi \leftrightarrow \psi \in \Gamma$ に存在する場合にのみ成立します。
:::

::: solution exr:psc-maximal-is-assignment
1. @lem:psc-truth-lemma、$\varphi \in \Gamma$ ($\overline{v}(\varphi) = 1$ の場合のみ)、$\varphi \in \Gamma_v$ の場合のみ。
2. $v(p) \neq u(p)$ として、$v(p) = 1$ と $u(p) = 0$ と言います。次に$p \in \Gamma_v$と$p \notin \Gamma_u$。
3. @def:psc-maximal-consistent の後に示されているように、各 $\Gamma_v$ は最大の一貫性を持っています。マップはパート 2 によって注入され、パート 1 によって続きます。
:::

::: solution exr:psc-infinite-path
1. これらは、$11$ のない文字列、@fig:psc-binary-tree のツリーです。その無限パスは、2 つの隣接するシンボル $1$ を持たないシーケンスです。それらは数え切れないほどたくさんあります。
2. ツリー: $0^n 1^m$ の最初のセグメントは、$k \leq n$ を含む $0^k$、または $j \leq m \leq n$ を含む $0^n 1^j$ です。これは無限であり、その唯一の無限パスは $0, 0, 0, \dots$ です。$n$ の場所に $1$ があるパスは、$1$ のみに続き、さらに $n$ の場所の後にツリーから出ます。
3. ツリーではありません: $10$ はセット内にありますが、その最初のセグメント $1$ はありません。
4. 条件はすべての初期セグメントに適用されるため、ツリー。その無限パスは、各初期セグメントに $0$ よりも $1$ が最大 1 つ多いシーケンスです (たとえば、$1, 0, 1, 0, \dots$ と $0, 0, 0, \dots$)。
:::

::: solution exr:psc-three-valued
1. $w(p) = \tfrac{1}{2}$、$w(q) = 1$ を考えてみましょう。次に、$\neg p = 0$ と $\neg q = 0$、つまり $\neg p \to \neg q = 1$ です。 $q \to p = (1 \to \tfrac{1}{2}) = \tfrac{1}{2}$も。式の値は $1 \to \tfrac{1}{2} = \tfrac{1}{2}$ です。
2. 2 つの値 $a$ と $b$ のうち、一方は最大でも他方であるため、$a \to b = 1$ または $b \to a = 1$ となり、最大値は $1$ になります。 @prop:psc-peirce-not-intuitionistic は 1 つの方向しか与えません。実際、$(p \to q) \vee (q \to p)$ は直観的に導出できませんが、クリプキ モデルでは [@vandalen2013] が示されています。
3. $p = 0$、$\neg p = 1$で。 $p = \tfrac{1}{2}$、$p = 1$、$\neg p = 0$、$\neg \neg p = 1$。したがって、値は常に $1$ になります。この式は [@vandalen2013] も直観的に導き出すことはできません。 3 つの値は一部の非導出性を示しており、すべてを示すことはできません。
:::

::: solution exr:psc-finite-cover
各代入により一部の $\varphi \in \Gamma$ が真になるため、$\Delta = \{\neg \varphi : \varphi \in \Gamma\}$ を満たす代入はありません。 @thm:psc-compactness のパート 1 では、$\Delta$ の有限部分集合 $\{\neg \varphi_1, \dots, \neg \varphi_k\}$ は満たされません。したがって、各代入により $\varphi_i$ の一部が true になり、$\varphi_1 \vee \dots \vee \varphi_k$ はトートロジーになります。
:::

::: solution exr:psc-konig-from-compactness
ツリー $T$ には、それぞれの長さ $n$ のノードがあります。すべてのノードの長さが $n$ 未満の場合、$T$ には最大でも $2^n - 1$ メンバーが含まれます。 $\Gamma$ には、$n$ ごとに、長さ $n$ の文字列 $\sigma \in T$ に対する $p_\sigma$ の論理和、つまり有限で空でない論理和が含まれるようにします。同じ長さの異なる文字列 $\sigma$、$\tau$ には $\neg (p_\sigma \wedge p_\tau)$、$\sigma \notin T$ には $\neg p_\sigma$、$\sigma$ と $i \in \{0, 1\}$ には $p_{\sigma i} \to p_\sigma$ を追加します。 $\Gamma$ の有限サブセットは、最大 $N$ の長さの文字列を指します。長さ $N$ の $\tau \in T$ をとり、$\sigma$ が $\tau$ の最初のセグメントであるときに、$p_\sigma$ を真とします。これはサブセットを満たします。コンパクトさでは、$v$ の一部が $\Gamma$ を満たします。各 $n$ に対して、長さ $n$ の文字列 $\sigma^{(n)}$ が 1 つだけあり、$p_{\sigma^{(n)}}$ が true であり、それは $T$ にあります。最後の式は、$\sigma^{(n)}$ を $\sigma^{(n + 1)}$ の初期セグメントにするため、これらの文字列は 1 つの無限パスの初期セグメントになります。
:::

::: solution exr:psc-order-extension
1. 式 $p_{x, x}$ は反射性を与えます。式 $p_{x, y} \wedge p_{y, x} \to \bot$ は反対称を与え、第 3 種は推移性を与え、$p_{x, y} \vee p_{y, x}$ は全体性を与えます。 $x \leq y$ に対する式 $p_{x, y}$ は、$x \preceq y$ を与えます。
2. $Y$ のサイズの帰納法により。空集合はクリアです。空ではない有限 $Y$ には最小要素 $m$ があります。$Y$ の厳密に減少する連鎖は有限であるため、$Y$ の $y \neq m$ には $y \leq m$ はありません。帰納法の仮説に従って $Y \setminus \{m\}$ を順序付けし、$m$ を最初に置きます。 $x \leq y$ と $x \neq y$ の場合は、$y \neq m$ となるため、最初に来る $x = m$ か、または両方が $Y \setminus \{m\}$ にあり、順序には $\leq$ が含まれます。
3. $\Gamma$ の有限サブセット $\Delta$ は、有限多くの要素について言及します。 $Y$ をそれらのセットとします。パート 2 で完全に $Y$ を注文し、$x$、$y \in Y$、および $x$ が $y$ より前または等しい場合に $p_{x, y}$ を true とします。 $\Delta$ の各式は $Y$ の要素のみについて言及しているため、成立します。コンパクトさでは $\Gamma$ が満足でき、パート 1 が全体の順序を示します。
:::

::: solution exr:psc-three-colors
$u \in V$ および $c \in \{1, 2, 3\}$ の変数 $p_{u, c}$ を取得します。 $\Gamma$ に、$c \neq d$、各頂点 $u$、および各エッジ $\{u, w\}$ および各 $c$ の $p_{u, 1} \vee p_{u, 2} \vee p_{u, 3}$ および $\neg (p_{u, c} \wedge p_{u, d})$ を含めます。 $\Gamma$ を満たす割り当てでは、各頂点に 1 つの色が与えられ、各エッジの端には異なる色が与えられます。 $\Gamma$ の有限サブセットは、頂点の有限セット $W$ を指します。仮説に従って、頂点間のエッジで $W$ に色を付け、$u \in W$ の色が $c$ の場合、$p_{u, c}$ を true とします。これはサブセットを満たします。 $\Gamma$はコンパクトさで満足です。
:::

::: solution exr:psc-interpolation
1. $v$ が $\varphi$ を満たすようにします。 $v(p) = 1$ の場合、$\top$ の値は $1$ であるため、$\varphi[\top/p]$ は $v$ の下の $\varphi$ の値を持ち、つまり $1$ になります。 $v(p) = 0$の場合、$\varphi[\bot/p]$も同様です。ということで$\models \varphi \to \varphi'$。ここで、$v$ が $\varphi[\top/p]$ を満たすようにし、$v'$ が $v'(p) = 1$ を除いて $v$ と一致するようにします。この場合、$\varphi[\top/p]$ では $p$ が発生しないため、$v'$ は $\varphi$ を満たします。したがって、$\psi$ では $p$ が発生しないため、$v'$ は $\psi$ を満たし、$v$ も満たします。 $\varphi[\bot/p]$のケースは$v'(p) = 0$と同じです。
2. 各ステップでは、$\psi$ にない 1 つの変数が削除され、変数は追加されません。 $\models \varphi \to \varphi'$ と $\models \varphi' \to \psi$ を維持します。最後のステップの後、$\models$ の推移性により、$q_1, \dots, q_m$、$\models \varphi \to \chi$、$\models \chi \to \psi$ 間の変数を持つ $\chi$ が得られます。
3. この場合、$\chi$ には変数がないため、各割り当てで同じ値になります。値が $0$ の場合、$\varphi$ は満たされず、$\chi$ は $\bot$ と同等です。 $1$ の場合、$\psi$ はトートロジーであり、$\chi$ は $\top$ と同等です。
:::

::: solution exr:psc-rows
1. $\Delta_v = \{p_1^v, \dots, p_n^v\}$と書きます。第 3 章では、$\neg \psi$ は $\psi \to \bot$、$\leftrightarrow$ は $\to$ および $\wedge$ と読み替えられるため、以下のケースはすべての式をカバーしています。変数の場合は、$p_i^v \in \Delta_v$。 $\bot$、$\bot^v = \neg \bot$ の場合、$[\bot]^1$ から ${\to}\mathrm{I}$ によって派生されます。 $\psi \wedge \chi$ の場合: 両方が true の場合、${\wedge}\mathrm{I}$。 $\psi$ が false の場合、$[\psi \wedge \chi]^1$ を想定し、${\wedge}\mathrm{E}$ および ${\to}\mathrm{E}$ を $\neg \psi$ および ${\to}\mathrm{I}^1$ に適用します。 $\psi \vee \chi$ の場合: いずれかが true の場合、${\vee}\mathrm{I}$。両方が false の場合、$[\psi \vee \chi]^1$ 上の ${\vee}\mathrm{E}$ は両方の場合で $\bot$ を返し、${\to}\mathrm{I}^1$ を返します。 $\psi \to \chi$ の場合: $\chi$ が true の場合、排出リーフのない ${\to}\mathrm{I}$ を使用します。 $\psi$ が false の場合、$[\psi]^1$ と $\neg \psi$ から、${\bot}\mathrm{E}$ によって $\bot$ と $\chi$ が導出され、次に ${\to}\mathrm{I}^1$ が導出されます。 $\psi$ が true で、$\chi$ が false の場合、$[\psi \to \chi]^1$ を仮定し、$\chi$ を導出し、次に $\bot$ を導出し、${\to}\mathrm{I}^1$ を適用します。
2. 各 $v$ のトートロジー $\varphi^v = \varphi$ の場合。 $v$と$v'$は$p_n$のみ異なるものとする。パート 1 では、$\Delta \cup \{p_n\} \vdash \varphi$ と $\Delta \cup \{\neg p_n\} \vdash \varphi$ が示されます。ここで、$\Delta = \{p_1^v, \dots, p_{n - 1}^v\}$ です。 $p_n \vee \neg p_n$に${\vee}\mathrm{E}$を乗せてカット、$\Delta \vdash \varphi$。 $p_{n - 1}, \dots, p_1$ に対して繰り返して、$\vdash \varphi$ を取得します。
3. $2^n$ から $p_1, \dots, p_n$ への割り当てごとに 1 つ。
:::

::: solution exr:psc-craig
1. $\gamma$、$p$、および $\gamma'$ を満たす $v$ は、両方のセットを満たすため、$p \leftrightarrow p'$ を満たし、したがって $p'$ も満たします。
2. 式 $\gamma \wedge p$ には変数 $p, q_1, \dots, q_m$ があり、$\gamma' \to p'$ には変数 $p', q_1, \dots, q_m$ があります。 @exr:psc-interpolation は、$\models (\gamma \wedge p) \to \chi$ と $\models \chi \to (\gamma' \to p')$ を使用すると、$q_1, \dots, q_m$ で $\chi$ になります。 2 番目 (@prop:plf-substitution) の $p'$ を $p$ に置き換えます。 $\chi$は変わらないので$\models \chi \to (\gamma \to p)$。 2 つから $\gamma \models p \to \chi$ と $\gamma \models \chi \to p$ が与えられるため、$\Gamma \models p \leftrightarrow \chi$ になります。
3. 最初のセットは$\chi = q_1 \wedge q_2$。 2 つ目は、$p$ と $q_1$ のどちらかが true であることを示しているため、$\chi = \neg q_1$ になります。
:::

::: solution exr:psc-de-bruijn-erdos
1. $u \in V$ および $c \leq k$ の変数 $p_{u, c}$ と、$k$ 色を使用した @exr:psc-three-colors の式を取得します。有限部分集合は仮説によって満たされます。リンデンバウムの補題の代わりに @thm:psc-lindenbaum-zorn を使用すると、この変数セット (@sec:psc-zorn) の完全性の証明が成り立ちます。 @thm:psc-compactness の証明は完全性、健全性、@prop:pnd-finite-assumptions のみを使用するため、これも成立します。したがって、セットは満足できるものであり、満足のいく割り当ては色付けです。
2. $G$ に頂点 $\mathbb{N}$ と、任意の 2 つの頂点間のエッジがあるとします。 $n$ 頂点を持つ有限部分グラフは、$n$ 色で着色されます。 $G$ を $k$ カラーで着色すると、2 つの頂点 $0, \dots, k$ が同じ色になり、それらはエッジで結合されます。
3. これは、このグラフのパート 1 の対比です。 $k = 2$ の場合は、長さが $1$ の辺を持つ三角形の 3 つの角を取ります。それぞれ2つずつ結合しているので3色必要になります。
:::

::: solution exr:psc-post
1. $\varphi^\circ$ には変数がないため、その値は各割り当てで同じになります。 $\top$ と $\bot$ には、$v$ が置換する変数に与える値 $1$ と $0$ があるため、その値は $\overline{v}(\varphi)$ です。したがって、値は $0$ です。
2. $\neg \varphi^\circ$ はトートロジーなので、@cor:psc-strong-completeness による $\vdash \neg \varphi^\circ$ となります。新しいシステムでは、$\varphi^\circ$ は仮定のないリーフであり、${\to}\mathrm{E}$ は $\bot$ を与えます。そして、${\bot}\mathrm{E}$ は各式を導き出します。
:::

::: solution exr:psc-compute-branch
1. 検索では、$r$、$q$、$p$ の順で、$12$ ノードの後に同じ割り当て $p = 0$、$q = 1$、$r = 1$ が見つかります。 $p$、$q$、$r$の順では$6$が必要でした。式 $p \vee q$ と $\neg p$ には最後の変数 $p$ が含まれているため、深さ $3$ より前のノードはカットされません。
2. $p_1, \dots, p_n$ の順序で、検索は $31$、$511$、$8191$、および $131071$ ノード、つまり $2^{n + 1} - 1$ を訪問します。各式には $p_n$ が含まれているため、深さ $n$ より上のノードはカットされません。検索では、$1$ の前に $0$ が試行され、すべての値が $1$ である唯一の満足のいく割り当ては最後のリーフです。 $p_n, \dots, p_1$ の順序で、$9$、$17$、$25$、$33$ ノード、つまり $2n + 1$ を訪問します。ノード $p_n = 0$ は、式 $p_n$ によって一度にカットされます。その後、各深度で値 $0$ が 1 つの式 $p_n \to p_i$ によってカットされ、値 $1$ が続きます。
:::
