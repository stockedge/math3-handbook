---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:msbl-opening
1. $B \subseteq T$ を $m'(B) = m(f^{-1}(B))$ とします。プリイメージは素の結合を尊重するため、プロパティ 3 は true です。性質 2 は、$f$ および $m'(T) = m(S) = 1$ に関する仮説です。
2. 最初のステップで失敗します。$A_n \in U$ は $5 > n$ を意味するため、$n \ge 5$ の場合は $A_n \notin U$ になります。実はこの$U$は全ての交差点下が通行止めになっています。 2 つの関数は、$5$ で同じ値を持つ場合にのみ、$U$ のセット上で等しくなります。 $f_n(5) = \max(5 - n, 0)$ 以降、関数 $f_n$ と $n \ge 5$ は、そのようなセットでは同等です。
3. そうでない場合、各セット $S \setminus g^{-1}(\{n\})$ は $U$ 内にあります。交差点は空いており、$U$ にもあります。
:::

::: answer chk:msbl-measurable
1. はい。 $0$ を含むセットの各交差には、$0$ が含まれます。したがって、「非主」という言葉がなければ、それぞれの不可算基数は測定可能になります。
2. 数えられるほど多くのメジャー $0$ セットにメジャー $0$ の和集合があるため、少なくとも 1 つの $B_n$ は大きくなります。セットがペアごとに素である場合、ちょうど 1 つが大きくなります。そうでない場合は、多くが大きくなる可能性があります。
3. 各 $\xi < \kappa$ のセット $\kappa \setminus \{\xi\}$ は $U$ にあります。これらは $\kappa < \kappa^+$ セットであり、それらの交差部分は空です。
4. 失敗しません。 $2^\omega \ge \omega_1$ があり、$U$ は $\aleph_1$ 完全であるため、$\omega$ セットの交差部分 $A_\alpha$ は大きくなります。したがって、$\omega_1$ には非プリンシパルの $\aleph_1$ 完全限外フィルターはありません。これは @thm:club-ulam の 2 番目の証明です。
:::

::: answer chk:msbl-normal
1. $f$ の下のプリイメージは交差を考慮するため、$D$ は $\kappa$ 完全です。各 $f^{-1}(\{\gamma\})$ には最大でも 1 つの要素があるため、$D$ は非プリンシパルです。後続順序数のセットは $D$ にあります。 $g(\alpha + 1) = \alpha$ とし、もう一方の $\xi$ を $g(\xi) = 0$ とします。次に、$D$ のセットの $g(\xi) < \xi$。ただし、$g$ は後続の 1 つでのみ $\gamma$ の各値を取るため、$D$ のどのセットでも定数になります。
2. 大規模なセット上のアイデンティティ。 $g <_U \mathrm{id}$ の場合、大規模なセットでは $g$ は一定であるため、$g \notin \mathcal{F}$ になります。したがって、恒等式は $\mathcal{F}$ の最小関数です。 $h$ が別の場合、$h <_U \mathrm{id}$ も $\mathrm{id} <_U h$ も真ではないため、$h =_U \mathrm{id}$ になります。
3. 開始時: $\omega_1$ は測定できないため、通常の限外フィルターはありません。各 $\alpha$ に対して、1 つの色を含む無数のセット $H_\alpha$ を選択することができます。ただし、無算集合の対角交点は $\{0\}$ になる可能性があります。
4. $\kappa$ より少ない色であれば、無限に多くの色が可能です。 $\kappa$ 色の場合、定理は誤りです。 $\kappa$のペアしかないので、各ペアに異なる色を与えることができます。したがって、3 つの点を含むセットは均質ではありません。
:::

::: answer chk:msbl-ultrapower
1. 要素 $[c_\emptyset]$。 $=_U$ のクラスは、$\{s : f(s) = \emptyset\} \in U$ を含むすべての $f$ で構成されます。このような大規模なセットの外では、$f$ は任意の値を持つことができます。
2. 式「$z = \{x, y\}$」は、各 $s$ の $f(s), a(s), b(s)$ に当てはまります。 @thm:msbl-los では、$[f], [a], [b]$ の $M$ にも当てはまります。 $M$ は推移的であるため、$\mathbf{V}$ でも真になります。
3. $\neg \varphi$のステップ内。フィルターの場合、$A \notin U$ は $S \setminus A \in U$ を意味しません。
4. $([f_n])_{n \in \omega}$ というシーケンスが $\mathbf{V}$ に存在します。この文は、そのようなシーケンスの定義を満たす *超能力の要素* は存在しないとだけ述べています。したがって、$\operatorname{Ult}(\mathbf{V}, U)$ の要素はこれを表しません。
:::

::: answer chk:msbl-embedding
1. $\alpha < \kappa$ の場合、$\alpha = j(\alpha)$ があり、$\alpha \in X$ の場合にのみ $j(\alpha) \in j(X)$ があります。 $X \subseteq \beta < \kappa$の場合は$j(X) \subseteq j(\beta) = \beta$。つまり$j(X) = X$。
2. $\kappa = [\mathrm{id}]$ なので、関数 $\xi \mapsto \xi + 1$ は $\kappa + 1$ を表し、$\xi \mapsto 2^{|\xi|}$ は $(2^\kappa)^M$ を表します。これらの順序数の定義は @thm:msbl-los です。
3. いいえ。$j(\alpha) = \alpha$ の上限は $\kappa$ および $\kappa < j(\kappa)$ です。
4. いいえ。番号と $\omega$ には $\Delta_0$ の定義があるため、$j(n) = n$ と $j(\omega) = \omega$ になります。したがって、$\kappa > \omega$、および @thm:msbl-embedding のパート 2 によって、$\kappa$ が測定可能になります。その後、アクセスできなくなり、$\omega_1$ もアクセスできなくなります。
:::

::: answer chk:msbl-scott
1. 最後に。依然として $M = \mathbf{V}$ が得られ、$\kappa$ と $j(\kappa)$ は両方とも測定可能です。しかし、2 つの異なる測定可能な基数は矛盾しません。 $\kappa$ の場合は、代わりに $U \notin M$ を使用できます。
2. はい、たとえば $N = \mathbf{L}$ です。測定可能な基数が一貫している場合は、その逆も可能です。 $\kappa$ を $N = \mathbf{L}[U]$ (@exr:msbl-l-of-u) で計測可能とし、$\mathbf{V} = N[G]$ とします。ここで、$G$ により $\kappa$ は可算になります。次に、$U \cap N$ および $G$ をコード化するセット $A$ の $\mathbf{V} = \mathbf{L}[A]$。 $\mathbf{V}$ の測定可能な $\mu$ は $\kappa$ を上回っているため、$A \in V_\mu$ になります。これは @ex:msbl-l-of-real と矛盾します。
3. まさに、プリンシパルが $U$ のものです。 @thm:msbl-ultrapower-wf までに、限外濾過器 $U$ は可算的に完成する必要があります。非プリンシパルの場合は、@prop:msbl-least によって測定可能な基数が得られます。
:::

::: answer chk:msbl-reals-of-l
1. 可算 $X$ には可算 $\beta$ を伴う崩壊 $L_\beta$ があります。証明の最後のステップでは、各 $x \in P$ を $\pi(y)$ として書き込みます。このため、折りたたみはすべて $L_\kappa$ でなければなりません。したがって、$|X| = \kappa$ が必要です。
2. いいえ。$B$ の崩壊は $L_\kappa$ であるため、$B$ には $\kappa$ 順序数が含まれます。証明では $\kappa$ 色が存在しますが、@thm:msbl-rowbottom では必要な色が少なくなります。
3. はい。 @thm:msbl-silver では、$\mathbf{L}$ ではアクセスできません。 $\mathbf{V}$ のシーケンス $\aleph_0, \aleph_1, \aleph_2, \dots$ はその中で cofinal であり、このシーケンスは $\mathbf{L}$ の要素ではありません。
:::

::: answer chk:msbl-hierarchy
1. このポーズセットには $\kappa$ 要素が含まれています。したがって、$\kappa$ は $\kappa$ セット $A^0_r \cup A^1_r$ の和集合であり、それらはすべてメジャー $0$ を持つことができます。実際、$\kappa$ は $M[G]$ で数えられます。
2. まずは@cor:msbl-chの理論1のポーズでCHを強制法します。新しいモデルでは $\kappa$ が測定可能で、$n \ge 1$ では $\aleph_n^{\aleph_0} = \aleph_n$ が測定可能です。次に、$\aleph_n < \kappa$ 要素を持つ $\operatorname{Fn}(\omega_n \times \omega, 2)$ で強制法します。 @thm:cnch-continuum によって $2^{\aleph_0} = \aleph_n$ が得られ、$\kappa$ はまだ測定可能です。
3. $j : \mathbf{V} \to M$ と $V_{\kappa + 2} \subseteq M$ を組み合わせ、$U$ を $\kappa$ 上の非主 $\kappa$ 完全限外フィルターとします。すると$U \in V_{\kappa + 2}$なので、$U \in M$と$\kappa$は$M$で計測可能になります。したがって、「$j(\kappa)$ の下に測定可能な基数がある」ということは、$M$ では当てはまります。要素別では、$\kappa$ の下にあります。
4. $\lambda = \kappa$ の場合は、@prop:msbl-closure により両方の条件を満たします。 $\lambda = \kappa^+$ の場合はそうではありません。 $\alpha < \kappa^+$ の $j(\alpha)$ のシーケンスが $M$ にあるとします。 $\kappa$ から $\kappa^+$ までの関数は有界であるため、$j(\kappa^+)$ では cofinal になります。したがって、$j(\kappa^+)$ は、$M$ で最大 $\kappa^+ < j(\kappa^+)$ の同時ファイナリティを持ちます。ただし、$j(\kappa^+)$は$M$で正規です。
:::

::: answer chk:msbl-computing
1. $a = 1$ の場合、赤には $2, 4, 6, 8$、青には $3, 5, 7$ があるため、$H_1 = \{2, 4, 6, 8\}$ になります。そこからはすべてのペアが青になります。リストは $1$ (赤)、$2$、$4$、$6$ (青)、$8$ (無料) で、結果は $\{2, 4, 6, 8\}$ です。可能な限り大きくします。青のセットには偶数のみ、または奇数のみが含まれます。赤のセットには、最大で 1 つの偶数と 1 つの奇数が含まれます。
2. サイズは$100, 33, 11, 4, 1, 0$です。つまり、$t(100) = 5$と$h(100) = 1 + \lceil 4 / 3 \rceil = 3$です。
3. $t(6) = 3$ と $h(6) = 2$ が与えられるので、ポイントは 2 つだけです。束縛は真実より弱い。
:::

## 演習

::: solution exr:msbl-principal
すべてのセット $A_i$ に $a$ が含まれる場合、セットの数に関係なく、$\bigcap_i A_i$ には $a$ が含まれます。逆に$\mu > 2^{|S|}$にしましょう。次に、$U$ の *すべて* セットの交差 $A$ は $U$ にあるため、要素 $a$ を持ちます。セット $S \setminus \{a\}$ には $A$ が含まれていないため、$U$ には含まれません。したがって、$\{a\} \in U$、および $U$ がプリンシパルとなります。
:::

::: solution exr:msbl-small-unions
セット $N$ は、$S \setminus N \in U$ の場合に限り、$0$ を測定します。ド・モルガンの法則 $S \setminus \bigcup_i N_i = \bigcap_i (S \setminus N_i)$ によります。したがって、集合 $N_i$ の和集合に関するステートメントは、それらの補数の共通部分に関するステートメントです。

$S$ を $\mu$ よりも少ない部分に分割します。それらすべての測定値が $0$ であれば、$S$ の測定値は $0$ になります。そのため、1つの部分が大きくなります。 2 つの大きなパーツには $\emptyset \in U$ の交差があります。
:::

::: solution exr:msbl-omega
$\omega$ (@thm:club-ultrafilter-exists) には非主限外フィルターがあり、各限外フィルターは $\omega$ セットよりも少ない集合の下で閉じられています。したがって、「数えられない」だけが失敗します。証明の両方の部分が $\omega$ に当てはまります。つまり、有限集合の有限和集合は有限であり、$n < \omega$ に対して $2^n < \omega$ が当てはまります。

そのような限外濾過装置はありません。 $n > 0$ と $f(0) = 0$ を $f(n) = n - 1$ とします。続いて大型セットの$f(n) < n$。ただし、$f$ は各値を最大 2 回取り、有限セットのメジャーは $0$ になります。
:::

::: solution exr:msbl-not-moved
関数 $f$ は、$\kappa$ を最大 $\omega_5 < \kappa$ 部分に分割します。したがって、大規模なセットでは定数値 $\beta$ があり、$[f] = [c_\beta] = j(\beta) = \beta$ になります。 @prop:msbl-identity $j(\omega) = \omega$ および $j(\omega_5) = \omega_5$ による。要素別 $j(\{3, \omega\}) = \{j(3), j(\omega)\} = \{3, \omega\}$。要素別でも$j(\kappa + \alpha) = j(\kappa) + j(\alpha)$、$j(\alpha) = \alpha$。
:::

::: solution exr:msbl-small-sets
$U$ は非プリンシパルであるため、各セット $\{a\}$ にはメジャー $0$ があります。セット $A$ は、この種の $|A| < \kappa$ セットの結合です。したがって、@exr:msbl-small-unionsによって$0$を測定します。

この例では、$\kappa$ 上の非プリンシパル $\kappa$ 完全限外フィルター $D$ を取り上げ、$U = \{A \subseteq \kappa^+ : A \cap \kappa \in D\}$ とします。これは、$\kappa^+$ に $\kappa$ を含めた $D$ のイメージです。したがって、それは $\kappa$ 完全かつ非プリンシパルであり、$\kappa$ 自体はその中の大きなセットです。
:::

::: solution exr:msbl-club
$f(\xi) = \sup(C \cap \xi)$ を $\sup \emptyset = 0$ とします。 $\xi \notin C$ と $\xi > 0$ にしましょう。次に、$C$ が閉じているため、$f(\xi) < \xi$ になります。 $C \notin U$ だとします。次に、$C$ から素な大規模セット $A$ 上の $f(\xi) < \xi$。したがって、$f$ は、大きな $B \subseteq A$ 上で定数値 $\gamma$ を持ちます。 $\delta$ を $\gamma$ 上の $C$ の要素とする。 $\xi > \delta$の場合は$f(\xi) \ge \delta > \gamma$があるので、$B \subseteq \delta + 1$となります。このセットには $\kappa$ よりも要素が少なく、矛盾しています。

埋め込みの場合: $j(C)$ は要素によって $j(\kappa)$ で閉じられます。 $j(C) \cap \kappa = C$ がありますが、これは $\kappa$ では無制限です。ということで$\kappa \in j(C)$。 $U$が正常なので$\kappa = [\mathrm{id}]$、@prop:msbl-identityのパート3で$C \in U$となります。
:::

::: solution exr:msbl-regular-cardinals
順序数 $\alpha > 0$ は、$\operatorname{cf} \alpha = \alpha$ および $\alpha > 1$ の場合に限り、無限の正規基数です。その主張が間違っていると仮定します。続いて大型セットの$\operatorname{cf} \alpha < \alpha$。したがって、すべての $\alpha \in A$ には、$\gamma < \kappa$ と $\operatorname{cf} \alpha = \gamma$ を備えた大きな $A$ があります。

$\alpha \in A$ の場合、$\alpha$ がすべての $c_\alpha(\delta)$ よりも最小の順序になるように $c_\alpha : \gamma \to \alpha$ を選択します。各 $\delta < \gamma$ について、マップ $\alpha \mapsto c_\alpha(\delta)$ は $A$ のアイデンティティの下にあります。したがって、大規模なセット $A_\delta \subseteq A$ では定数値 $e(\delta)$ になります。 $\gamma < \kappa$ セット $A_\delta$ の交差は大きくなります。ただし、その中の各 $\alpha$ は、すべての $e(\delta)$ よりも最小の順序数です。したがって、それはせいぜい 1 つの要素、つまり矛盾を持っています。
:::

::: solution exr:msbl-gch
$U$ を、$U$ のセット上の $2^\alpha = \alpha^+$ など、$\kappa$ 上の通常の限外フィルターとします。方程式が各無限基数 $\alpha < \kappa$ に当てはまる場合、$\kappa$ より下の無限基数が @prop:msbl-many-inaccessibles によってセットを形成するため、各通常のウルトラフィルターはこの特性を持ちます。 @thm:msbl-los により、$2^\kappa = \kappa^+$ という文は、$\kappa = [\mathrm{id}]$ 以降、$M$ では true になります。したがって、$M$ には、$\mathcal{P}(\kappa)$ から $(\kappa^+)^M$ への全単射があります。 @prop:msbl-closure による $M$ には、$\kappa$ のすべてのサブセットが含まれます。 $\mathbf{V}$ の枢機卿 $\kappa^+$ は、$M$ の枢機卿でもあるため、$(\kappa^+)^M \le \kappa^+$ になります。したがって、$2^\kappa \le \kappa^+$ は $\mathbf{V}$ になります。
:::

::: solution exr:msbl-v-kappa
@lem:msbl-critical のパート 3 により、各 $x \in V_\kappa$ は $x = j(x) \in M$ を満たします。ランクは絶対なので$V_\kappa = (V_\kappa)^M \in M$。 $X \subseteq V_\kappa$にしましょう。 $x \in V_\kappa$ の場合、$x = j(x) \in j(X)$ の場合に限り、$x \in X$ があります。つまり、$X = j(X) \cap V_\kappa$、そしてこのセットは$M$にあります。したがって、$V_{\kappa + 1} \subseteq M$。

限外フィルター $U$ は $\kappa$ のサブセットのセットであるため、$U \in V_{\kappa + 2}$ になります。 @prop:msbl-closure $U \notin M$ のパート 3 による。
:::

::: solution exr:msbl-principal-ult
$f(a) = g(a)$ の場合に限り $f =_U g$ があり、$f(a) \in g(a)$ の場合に限り $f \in_U g$ があります。したがって、$[f] \mapsto f(a)$ は明確に定義され、単射的であり、両方向の関係を尊重します。各セットの $x$ は、$a$ における $c_x$ の値です。したがって、マップは推移的クラス $\mathbf{V}$ への同型写像です。 @thm:msbl-ultrapower-wfの独自性により崩壊です。つまり、$M = \mathbf{V}$と$j(x) = c_x(a) = x$です。
:::

::: solution exr:msbl-limits
$U$ を正常とします。 @prop:msbl-many-inaccessibles の証明により、$\mathbf{V}$ のアクセスできない基数は $M$ ではアクセスできません。 $\kappa$ の下には $\kappa$ があります。したがって、「$\kappa$ はアクセスできない基数のアクセスできない制限である」は $M$ では当てはまります。 $\kappa = [\mathrm{id}]$ 以降、このプロパティを持つ $\alpha < \kappa$ のセット $A$ は $U$ にあります。したがって、$\kappa$ 要素があります。

各 $\alpha \in A$ は $M$ で同じプロパティを持ち、$A$ は $\kappa$ で無制限です。したがって、$\kappa$ は、$M$ における新しい種類の基数のアクセス不可能な制限になります。以前と同様、$\alpha < \kappa$ の大きなセットにはこの特性があります。
:::

::: solution exr:msbl-tree-property
$T$ には $\kappa$ レベルがあり、それぞれのノード数は $\kappa$ よりも少ないため、$|T| = \kappa$ になります。したがって、セット $T$ には非プリンシパル $\kappa$ 完全限外フィルター $U$ があります。 $\alpha < \kappa$にしましょう。 $\kappa$ は規則的であるため、$\alpha$ までのレベルのノードは、$\kappa$ よりも少ない要素のセットを形成します。したがって、レベル $\alpha$ より上のノードのセットは大きくなります。それらはそれぞれ、レベル $\alpha$ のちょうど 1 つのノードの上にあります。これにより、大きなセットが $\kappa$ よりも少ない部品に分割されます。したがって、$B_\alpha = \{y \in T : x_\alpha < y\}$ が大きいレベル $\alpha$ には $x_\alpha$ が 1 つだけ存在します。

$\alpha < \beta$ にしましょう。セット $B_\alpha \cap B_\beta$ は大きいため、要素 $y$ を持ちます。 $y$ の下のノードは線形に順序付けされており、$x_\alpha$ と $x_\beta$ はそのうちの 2 つです。つまり$x_\alpha < x_\beta$。したがって、ノード $x_\alpha$ は、各レベルを満たすブランチを形成します。
:::

::: solution exr:msbl-iterate
1. ステートメントは、「$U$ は、$\kappa$ 上の非プリンシパル $\kappa$ 完全ウルトラフィルターです」であり、これに $j$ を適用します。したがって、$M$ の @prop:msbl-identity は $\operatorname{crit}(k) = j(\kappa)$ となります。
2. $\mathbf{V}$ において、集合 $j(x)$ は式 $\chi(U, x)$: 「$U$ によるウルトラパワーの要素 $[c_x]$」の値です。要素別の $j(j(x))$ は、$j(U)$ および $j(x)$ の $M$ の $\chi$ の値であり、これは $k(j(x))$ です。

クラス $M$ は、式 $\mu(U, \cdot)$ によって定義されます。 $M$ では、$j(U)$ と同じ式で $N$ が定義されます。 $a \in M$ と $\varphi$ を式とします。次に、「$\varphi^M(a)$」は、$U$ および $a$ に関するステートメントです。要素として、$\varphi^N(j(a))$ が true の場合にのみ true になります。したがって、$j \restriction M$ は $N$ への基本的な埋め込みです。 2 つのマップは異なります。$\kappa < j(\kappa) = \operatorname{crit}(k)$ 以降の $k(\kappa) = \kappa$ ですが、$j(\kappa) > \kappa$ です。
3. $X \subseteq \kappa \times \kappa$ の場合は $X_\alpha = \{\beta : (\alpha, \beta) \in X\}$ とします。 $X \notin U^2$ の場合、大規模セットでは $X_\alpha \notin U$。これらの $\alpha$ の場合、$X$ の補数は $\alpha$ に大きな部分があるため、補数は $U^2$ になります。 $U^2$ 内の $\kappa$ セットよりも少ない場合は、$\alpha$ の大きなセットがすべてに適しています。これらの $\alpha$ では、$\alpha$ での部品の交差部分が大きくなります。したがって、$U^2$ は $\kappa$ を完全に備えた限外フィルターです。 1足でのセットではございません。

$\kappa \times \kappa$ 上の関数 $f$ の場合、$F(\alpha)$ を $\kappa$ 上の関数 $\beta \mapsto f(\alpha, \beta)$ とします。次に、$[F]$ は $M$ のドメイン $j(\kappa)$ を持つ関数であるため、$N$ の要素 $e(f)$ を表します。 $U$のための@thm:msbl-losにより、
$$ \{\beta < j(\kappa) : FZXQ0QXZ \in GZXQ1QXZ\} \in j(U) \iff \{\alpha : \{\beta : f(\alpha, \beta) \in g(\alpha, \beta)\} \in U\} \in U . $$
したがって、$f \in_{U^2} g$ の場合にのみ $e(f) \in e(g)$ となり、同等の場合にも同じことが当てはまります。ドメイン $j(\kappa)$ を持つ $M$ の各関数は、値がドメイン $\kappa$ を持つ関数である一部の $F$ の $[F]$ です。したがって、$e$ は、$U^2$ によるウルトラパワーから $N$ への同型写像を与えます。値 $x$ の定数関数の場合、関数 $[F]$ は値 $j(x)$ の定数です。したがって、$k(j(x))$を表します。
:::

::: solution exr:msbl-l-of-u
1. @thm:cstr-l-of-a のパート 1 と $A = U$ により、$U \cap \mathbf{L}[U] \in \mathbf{L}[U]$ が得られ、$\mathbf{L}[U]$ は ZFC の内部モデルです。そこで定義を確認します。 $\kappa$ は、$\mathbf{V}$ の不可算基数であるため、$\mathbf{L}[U]$ でも不可算です。 $\mathbf{L}[U]$ の $X \subseteq \kappa$ の場合、$X$ と $\kappa \setminus X$ の 1 つが $U$ にあり、両方とも $\mathbf{L}[U]$ にあります。 $W$には要素が1つのセットはありません。 $W$ 内の $\kappa$ セットより少ないファミリーが $\mathbf{L}[U]$ の要素である場合、その交差は $\mathbf{L}[U]$ と $U$ にあります。つまり、$W$にあります。 $f \in \mathbf{L}[U]$ が $W$ のセットのアイデンティティより下にある場合、$\{\alpha : f(\alpha) = \gamma\} \in U$ を持つ $\gamma$ が存在します。このセットは$\mathbf{L}[U]$なので$W$になります。
2. $W \in \mathbf{L}[U]$ があるので、@thm:cstr-l-of-a の 2 番目のクレームによって $\mathbf{L}[W] \subseteq \mathbf{L}[U]$ になります。逆に$\mathbf{L}[W] \subseteq \mathbf{L}[U]$以降は$U \cap \mathbf{L}[W] = W \cap \mathbf{L}[W]$。このセットは$\mathbf{L}[W]$です。したがって、$N = \mathbf{L}[W]$ に対する同じ要求により、$\mathbf{L}[U] \subseteq \mathbf{L}[W]$ が得られます。 $\mathbf{L}[W]$ のステージは、$W$ を含む内部モデル $\mathbf{L}[U]$ でも同じです。したがって、そこには $\mathbf{V} = \mathbf{L}[W]$ が当てはまります。
:::

::: solution exr:msbl-real-valued
1. $A$ は原子ではないため、$0 < m(B) < m(A)$ を含む $B \subseteq A$ が存在します。 $B$ および $A \setminus B$ の 1 つは、最大 $m(A) / 2$ のプラスの測定値を持ちます。尺度が $\varepsilon$ 未満になるまでこれを繰り返します。
2. $a = m(A)$ にしましょう。 $B_0, \dots, B_{n - 1}$ を、合計メジャー $b_n \le a / 2$ を持つ $A$ の素のサブセットとする。 $s_n$ を、$m(B) \le a / 2 - b_n$ を持つすべての $B \subseteq A \setminus (B_0 \cup \dots \cup B_{n - 1})$ に対する $m(B)$ の上限とする。そんな$B_n$を$m(B_n) \ge s_n / 2$でお選びください。 $B$ をすべての $B_n$ の和集合とします。次に$m(B) \le a / 2$。 $m(B) < a / 2$ だとします。パート 1 には、$C \subseteq A \setminus B$ と $0 < m(C) < a / 2 - m(B)$ があります。各段で$C$の設定が可能でしたので、$n$は全て$m(B_n) \ge m(C) / 2$としました。そうすると、$m(B_n)$の合計は無限大となり、矛盾してしまいます。
3. パート 2 では、0 と 1 のすべての有限シーケンス $w$ に対するセット $S_w$ があり、$w$ の長さが $n$ の場合、$S_w$ は $S_{w0}$ と $S_{w1}$ および $m(S_w) = 2^{-n}$ の素和集合になります。各 $s \in S$ は、無限の数字のシーケンスを決定します。これらの 2 進数の数値を $\varphi(s)$ とします。プリイメージは素結合を尊重するため、$\nu$ にはプロパティ 3 があります。点 $x$ は、最大 2 つの区間 $[i / 2^n, (i + 1) / 2^n]$ 内にあります。したがって、$\varphi^{-1}(\{x\})$ は、長さ $n$ の $w$ を含む最大 2 つのセット $S_w$ と、各 $n$ の $\nu(\{x\}) \le 2 \cdot 2^{-n}$ に含まれます。つまり$\nu(\{x\}) = 0$。

各 $2^n$ 間隔には、少なくとも $2^{-n}$ のメジャー $\nu$ があります。共通するのはエンドポイントのみであるため、メジャーの合計は $1$ となり、それぞれのメジャーは $2^{-n}$ になります。したがって、$\nu$ とルベーグ測度は、これらの区間とすべてのボレル集合で等しくなります。ルベーグ メジャー $0$ のセットは、メジャー $0$ のボレル セットに含まれています。したがって、$\nu$ は、すべてのルベーグ可測集合のルベーグ測度に等しくなります。
4. $m$ を $\omega_1$ 上の関数とします。可算セットのメジャーは $0$ です。各 $\xi < \omega_1$ について、$n \in \omega$ のセット $A_{n, \xi}$ は素であり、それらの和集合 $\{\beta : \beta > \xi\}$ はメジャー $1$ を持ちます。したがって、$m(A_{n(\xi), \xi}) > 0$ を含む $n(\xi)$ があります。 1 つの番号 $n$ は、数え切れないほど多くの $\xi$ に対して $n(\xi)$ になります。これらの $\xi$ の場合、各 $f_\beta$ は単射であるため、セット $A_{n, \xi}$ はペアごとに素です。一部の $i$ については、その多くが $1 / i$ を超える尺度を持っています。これは $m(\omega_1) = 1$ と矛盾します。

パート 3 のように $\nu$ というメジャーがある場合、CH は false になります。 CH の下には $[0, 1]$ から $\omega_1$ への全単射があり、それは $\nu$ から $\omega_1$ を運びます。
:::

::: solution exr:msbl-kunen
1. @thm:msbl-embedding による $\kappa_0$ は測定可能な基数です。要素により、各 $\kappa_n$ は基数であり、$\kappa_0 < \kappa_1$ は $\kappa_n < \kappa_{n + 1}$ を与えます。つまり、$\lambda$は枢機卿です。数列 $s = (\kappa_n)_{n \in \omega}$ は、式を $j$ に置き換えて設定したものです。要素性により、$j(s)$ はドメイン $\omega$ と値 $j(s)(n) = j(\kappa_n) = \kappa_{n + 1}$ を持つシーケンスです。その最高値は $j(\lambda)$ であり、また $\lambda$ です。つまり、$j(\lambda) = \lambda$と$j(\lambda^+) = j(\lambda)^+ = \lambda^+$です。
2. 集合 $S$ は固定です。クラブの最初の $\omega$ 要素の最高値はクラブ内と $S$ 内にあります。各 $\beta < \lambda^+$ に対して、選択された公理により注入 $f_\beta$ が得られます。 $A_{\eta, \xi} = \{\beta \in S : \beta > \xi, \ f_\beta(\xi) = \eta\}$にしましょう。固定 $\xi$ の場合、$\lambda$ は固定の $A_{\eta, \xi}$ カバー $S \setminus (\xi + 1)$ を設定します。どれも静止していない場合、$\lambda$ クラブは、$S \setminus (\xi + 1)$ が静止していないことを示します。したがって、$A_{\eta(\xi), \xi}$ が静止しているような $\eta(\xi)$ があります。 $\lambda^+$はレギュラーなので、$\xi$は$\lambda^+$、$\eta$は1つが$\eta(\xi)$となります。この種の異なる $\xi$ の場合、$f_\beta$ は単射であるため、セット $A_{\eta, \xi}$ は素になります。そのうちの $\kappa_0$ を取り出し、残りの $S$ をそれらの 1 つに追加します。
3. セット $S$ は、$\lambda^+$ および $j(\lambda^+) = \lambda^+$ から定義されます。つまり、$j(S) = S$。次に、$j$ をステートメント「$(S_\alpha)_{\alpha < \kappa_0}$ は、和集合 $S$ を持つ $\lambda^+$ のペアごとに素な定常サブセットのシーケンスです」に適用します。 $j(\alpha)$ の新しいシーケンスの値は $j(S_\alpha)$ で、$\alpha < \kappa_0$ の場合は $j(\alpha) = \alpha$ です。
4. $C$ を、各 $\beta < \alpha$ の $j(\beta) < \alpha$ を含むすべての極限順順序数 $\alpha < \lambda^+$ のセットとする。 $j$～$\lambda^+$の制限は、$\lambda^+$～$\lambda^+$の機能であり、置き換えによるセットとなります。つまり、$\lambda^+$から$\lambda^+$までの各機能は$C$がクラブになります。 $\beta \in C \cap S$にしましょう。最高値が $\beta$ のシーケンス $(\beta_n)_{n \in \omega}$ があります。要素的には、$j(\beta)$ が $j(\beta_n)$ の上位です。これらは $\beta$ より小さいため、$j(\beta) \le \beta$ になります。したがって、$j(\beta) = \beta$。
5. $T_{\kappa_0}$ は固定なので、$\beta \in C \cap T_{\kappa_0}$ があります。 $S$ にあるので、一部の $\alpha < \kappa_0$ では $\beta \in S_\alpha$ になります。続いて$\beta = j(\beta) \in j(S_\alpha) = T_\alpha$。しかし、$T_\alpha$ と $T_{\kappa_0}$ は互いに素であり、矛盾しています。

選択により、注入 $f_\beta$ とセット $S_\alpha$ が与えられ、$\lambda^+$ が通常になります。クラス $M$ への埋め込みの場合、セット $T_{\kappa_0}$ は $M$ でのみ固定されます。クラブ $C$ が $M$ に存在する必要はなく、その場合、最後のステップは失敗します。
:::

::: solution exr:msbl-sixty
このアルゴリズムは、4 ポイントを 2 回、5 ポイントを 7 回、6 ポイントを 11 回見つけます。したがって、その最大のセットには 6 ポイントがあります。境界は `Bound(2, 2, 60)`、それは $h(60) = 1 + \lceil 5 / 2 \rceil = 4$ です。 `Largest` を使用した完全な検索では、18 のカラーリングで 8 ポイント、他の 2 つで 9 ポイントが見つかります。したがって、アルゴリズムは限界よりも優れていますが、依然として最良のセットには程遠いです。テスト `TestSixty` はこれらの数値をチェックします。
:::

::: solution exr:msbl-lean
```lean
import Mathlib.Order.Filter.CardinalInter
import Mathlib.Order.Filter.Ultrafilter.Basic

open Cardinal Set

universe u

theorem least_complete {α : Type u} (U : Ultrafilter α)
    [CountableInterFilter (U : Filter α)] (hU : ∀ a, {a} ∉ U)
    (least : ∀ (β : Type u) (D : Ultrafilter β),
      CountableInterFilter (D : Filter β) → (∀ b, {b} ∉ D) → #α ≤ #β) :
    CardinalInterFilter (U : Filter α) #α := by
  classical
  refine ⟨fun S hS hmem ↦ ?_⟩
  by_contra hnot
  have hN : (⋂₀ S)ᶜ ∈ U := Ultrafilter.compl_mem_iff_notMem.2 hnot
  obtain ⟨s₀, h₀⟩ : S.Nonempty := by
    rw [nonempty_iff_ne_empty]
    rintro rfl
    exact hnot (by simp)
  let f : α → S := fun x ↦
    if h : ∃ s ∈ S, x ∉ s then ⟨h.choose, h.choose_spec.1⟩ else ⟨s₀, h₀⟩
  have key : ∀ x ∈ (⋂₀ S)ᶜ, x ∉ (f x : Set α) := by
    intro x hx
    have h : ∃ s ∈ S, x ∉ s := by simpa using hx
    simp only [f, dif_pos h]
    exact h.choose_spec.2
  refine absurd (least S (U.map f) ?_ fun s hs ↦ ?_) (not_le.2 hS)
  · rw [Ultrafilter.coe_map]
    infer_instance
  · have h1 : f ⁻¹' {s} ∈ U := hs
    have h2 : (s : Set α) ∈ U := hmem s s.2
    refine U.empty_notMem (Filter.mem_of_superset
      (Filter.inter_mem (Filter.inter_mem h1 h2) hN) ?_)
    rintro x ⟨⟨hx, hxs⟩, hxN⟩
    have : f x = s := hx
    exact key x hxN (this ▸ hxs)
```

セット `S` のメンバーは `#α` よりも少なく、すべて `U` にあります。その交差が `U` にない場合、交差の補数は `U` にあります。関数 `f` は、この補数の各点 `x` を、`x` を含まない `S` のメンバーに送信します。画像 `U.map f` は、`S` の可算的に完全な限外フィルターです。それは非主です: `f x = s` との補数の点 `x` は `s` にはありませんが、`s` は大きいです。したがって、`least` は `#α ≤ #S` となり、矛盾します。証明では仮説 `hU` が使用されることはなく、Leanはそれを未使用の変数として報告します。この主張は、プリンシパル `U` にも当てはまります。
:::
