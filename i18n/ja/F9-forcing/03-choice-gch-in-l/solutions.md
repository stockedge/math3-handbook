---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:gchl-opening
1. いいえ、そのような $L_\alpha$ は可算であり、$\mathbf{V} = \mathbf{L}$ の下ではすべての実数が $\mathbf{L}$ にあるため、数え切れないほど多くなります。
2. $|L_{\omega_1}| = \aleph_1$以降はせいぜい$\aleph_1$。 @sec:gchl-gch には、$\mathbf{V} = \mathbf{L}$ の場合、正確に $\aleph_1$ の実数が含まれます。
3. パラメータもカウントする必要があります。これらは可算集合 $L_\omega$ の要素であるため、可算数の有限シーケンスのみが存在します。式と数列の組み合わせは数え切れないほどあります。
:::

::: answer chk:gchl-order
1. 最初の要素は $0$ で、$L_1$ の唯一の要素です。 2 つ目は $1 = \{0\}$ で、$L_2$ の唯一の新しい要素です。 3 番目は、@exr:gchl-order-v3 が示すように、$\{1\}$ です。
2. ケース 4 の場合、$a_x$ を選択します。パラメータは $L_\alpha$ の要素であり、その配列は $<_\alpha$ と比較されます。
3. すべての $z <_{\mathbf{L}} x$ は $L_{\alpha + 1}$ に含まれるため、これはサブセットです。必ずしも要素であるとは限りません。 $x$ がそのステージの最初の新しいセットではない場合、$\{z : z <_{\mathbf{L}} x\}$ には $L_\alpha$ にないセットが含まれます。 $L_{\alpha + 1}$ の要素は、$L_\alpha$ のサブセットです。
4. いいえ、コードの数は、その部品の数とともに複雑に増加します。証明のために必要なのは、コードの順序が適切で絶対的であることだけです。
:::

::: answer chk:gchl-condensation
1. $\omega_1 + 5$ の下の $X$ の順序数は、$\alpha$ および $\omega_1, \dots, \omega_1 + 4$ の下の順序数です。ということで$\pi(\omega_1 + 5) = \alpha + 5$。 $\omega_1$ と $\omega_1 \cdot 2$ の間の $X$ の順序数は、$\omega_1 + \gamma$ と $\gamma \in X \cap \omega_1$ です。ということで$\pi(\omega_1 \cdot 2) = \alpha + \alpha = \alpha \cdot 2$。
2. いいえ、$\omega_1 \not\subseteq \{\omega_1\}$ 以来です。パート 2 では、$\omega_1$ については何も述べられていません。実際に$\pi$で動かします。
3. $L_{\omega_1}$ の各要素は可算であるため、$X$ にある場合は $X$ のサブセットになります。したがって、$X$ は推移的であり、崩壊は恒等式であり、可算 $\beta$ の場合は $X = L_\beta$ です。
4. いいえ、崩壊は可算ですが、$\beta > \omega$ ごとに $V_\beta$ は不可算です。崩壊には$\omega + 1$が含まれているため、$\beta \le \omega$を含む$V_\beta$でもありません。
:::

::: answer chk:gchl-gch
1. 最後に: $|\beta| = \kappa$ は基数 $\kappa$ に対して $\beta < \kappa^+$ を与えます。 $\omega + \omega$ の場合、引数はサイズ $\aleph_0$ の $X$ で機能し、ステージ $\omega_1 = |\omega + \omega|^+$ を与えます。
2. この場合、$\pi(A)$ は定義されず、$A$ については何もわかりません。崩壊はまだ段階ですが、$A$ がその中にいる必要はありません。
3. $\omega$ から $\omega$ までの関数は $\omega \times \omega$ の部分集合であり、ペアの部分を追加した後の可算推移集合になります。 @ex:gchl-powers の後の引数により、これらの関数はすべて $L_{\omega_1}$ に含まれます。
4. $\sigma$ が $L_\delta$ で true であることだけがわかります。順序数の $\delta$ はリフレクションから来ており、任意のサイズを持つことができます。 $A \in L_\delta$ の段階が必要ですが、証明の前には限界がありません。
:::

::: answer chk:gchl-consistency
1. 次に、ZF は @thm:gchl-consistency によって矛盾しています。定理の証明により、ZF では矛盾が生じます。
2. これはモデルではなく証明で機能します。 ZF がクラス $\mathbf{L}$ に対する各公理の相対化を証明することを使用します。
3. いいえ、$\mathbf{L}$ の基数は $\mathbf{V}$ で数えられる可能性があります。 $\kappa$ を強制法的に折りたたむと、$\mathbf{L}$ は変化しないため、$\mathbf{L}$ ではアクセスできないままになります。
4. 「限界」の部分。基数 $\omega$ は $\omega_1$ の下にあり、それらの間に基数はありません。 $\mathbf{L}$ では、$\mathbf{V}$ の基数 $\omega_1$ を制限基数にすることができますが、1 である必要はありません。
:::

::: answer chk:gchl-diamond
1. はい。定常集合は、より大きな順順序数すべてのクラブを満たすため、有限個の点を削除しても定常状態を保ちます。後続順序数も変更できます。限界順序数はクラブを形成するため、$A$ がキャッチされる限界場所は依然として固定セットを形成します。
2. 可算モデルは、最初の *ペア* $(A, C)$ について説明します。 $A_\alpha$ は $A$ のイメージに違いないと推測され、クラブとともに $A$ が選ばれました。 $C_\alpha$ は推測ではなく、最終的には忘れてしまいます。
3. はい。 @prop:gchl-diamond-ch の証明では、実数ごとに $\alpha \ge \omega$ を 1 か所だけ使用します。
4. シーケンスの定義では、最初のペアは極限順序数でのみ取得されます。 $\alpha$ のクラブも、制限順序数のみに対して定義されます。順序数 $X \cap \omega_1$ は常に限界です。
:::

::: answer chk:gchl-suslin
1. 長さは自然数なので高さは$\omega$となります。シーケンス $1, 01, 001, 0001, \dots$ は無限のアンチチェーンを形成します。 $000\dots$ の最初のセグメントは、共最終分岐を形成します。
2. レベルは数え切れないほどのアンチチェーンになります。
3. $\alpha$ での推測は、$A \cap \alpha$ が $\alpha$ および $T \restriction \alpha = \alpha$ より下の最大のアンチチェーンである場合にのみ役立ちます。これは、クラブ $C$ の $\alpha$ にも当てはまります。固定の場所のセットは $C$ を満たしますが、1 つの場所は必要ありません。
4. $I_\alpha$ に $I_\gamma$ の終点が含まれている場合、2 つの間隔は、一方が他方の内側に収まらずに重なる可能性があります。その場合、包含による順序はツリーではなくなります。終点が回避されるため、後の間隔は前の間隔の内側にあるか、それから切り離されます。
:::

::: answer chk:gchl-relative
1. 集合 $X \cap \omega_1 = \alpha$ は順序数であるため、$\pi(A) = A \cap \alpha$ は $A$ と $\alpha$ にのみ依存します。 $A \subseteq \omega_2$ の場合、イメージ $\pi(A)$ は $X \cap \omega_2$ のすべてに依存しており、このセットには可能性が多すぎます。
2. $\alpha \ge \omega$ には $a \cap \alpha = a$ があります。したがって、$\mathbf{L}[a]$ の実数は、$\gamma = \omega_1^{\mathbf{L}[a]}$ の $\bigcup_\beta L_\beta[a] = L_\gamma[a]$ になります。
3. いいえ、これは $\mathbf{L}[a]$ の最初の不可算順序数です。 $\omega_1$ より小さい場合は、基数ではなく、$\mathbf{V}$ で数えられます。
4. $\mathbf{L}[b] \subseteq \mathbf{L}[a]$ なので、$\mathbf{L}[b]$ で数えられる各順序数は、$\mathbf{L}[a]$ でも数えられます。つまり、$\omega_1^{\mathbf{L}[b]} \le \omega_1^{\mathbf{L}[a]}$。
:::

::: answer chk:gchl-computing
1. 1 つの要素を含む $L_5$ の最初の新しいセット。 $L_4 \setminus L_3$ の要素はコード 4 で始まるため、要素がコード 4 を持つ唯一のセットです。そのコードは $2^4 = 16$ です。
2. 1 つの要素を含むセットである $\{1\}$ を定義します。式 $E_1$ はパラメーター $1$ を使用してすでに定義されているため、このシーケンスでは何も新しいものはありません。
3. $k$ごとに$k - 1 \in A_k$。つまり、$A = \emptyset$。
4. $n \ge 1$ごとに。 $k = 1$ の場所には、$\emptyset$ と $\{0\}$ の 2 つのサブセットのみがあります。両方を推測すると、各セットがそこに引っかかります。
:::

## 演習

::: solution exr:gchl-order-v3
$L_1 = \{0\}$ と $L_2 = \{0, 1\}$ なので、$0$ が 1 番目、$1$ が 2 番目になります。 $\{1\}$ および $2$ のセットは $L_3$ の新しいものであるため、$L_2$ の最初のコードが必要です。

$0$、$1$、$2$の番号は$0$、$1$、$3$となります。 $(1, 1) = \{\{1\}\}$があります。 $\{1\}$ の番号は $2^1 = 2$ なので、$\#(1, 1) = 2^2 = 4$ になります。次に、$\#\{(1,1)\} = 2^4 = 16$ と $\#\{(1,1), 0\} = 16 + 1 = 17$ なので、$(1, 1, 0) = \{\{(1,1)\}, \{(1,1), 0\}\}$ には番号 $2^{16} + 2^{17}$ が付けられます。同じく$\#(1, 1, 1) = 2^{16} + 2^{18}$。

*小さいコード。* コードは、$(u, v)$ と $u \ne v$ の番号 $2^{2^{\#u}} + 2^{2^{\#u} + 2^{\#v}}$ のペアです。コード $(0, 0, j)$ には、$u = (0, 0) = \{\{0\}\}$ と $\#u = 2$ があります。 $(k, i)$ と $k \le 1$ の他のペアには、$\#(0, 1) = 10$、$\#(1, 0) = 12$、$\#(1, 1) = 4$ という番号があり、$i \ge 2$ にはそれより大きな番号が付いています。コード $(2, \varphi)$、$(3, \varphi, \psi)$、および $(4, i, \varphi)$ には、タプルに $\varphi$ が含まれています。各コードの $\#\varphi \ge 48$ として、その番号は少なくとも $2^{2^{48}}$ です。したがって、$\#(1, 1, 0)$ より小さい番号のコードは、コード $(0, 0, j)$ の一部です。 $x_0 \in x_j$と言います。 $j = 0$ の場合、$\emptyset$ が定義されます。 $j \ge 1$ の場合、それ自体が $x_j$ の値である $L_2$ のサブセットを定義します。これらのセットはどれも新しいものではありません。

*2個セット* コード$(1, 1, 0)$は$x_1 = x_0$となります。 $a_1 = 1$ を使用すると、$\{1\}$ が定義されます。要素が 1 つあるセットのみを定義するため、$2$ は定義されません。 $\{1\}$のコードは$(1, 1, 0)$で、$2$の最初のコードの方が大きいです。 （$x_1 = x_1$と言うのは$(1, 1, 1)$です。）つまり、順番は$0, 1, \{1\}, 2$です。
:::

::: solution exr:gchl-contains-omega-one
$y \in X$ を空にしないようにします。 $L_{\omega_2} = H(\omega_2)$ には、$|y| \le \aleph_1$ 以降、$\omega_1$ から $y$ への関数があります。したがって、そのような関数 $f$ は $\omega_1$ として定義できるため、$X$ 内にあります。それぞれの $\gamma < \omega_1$ には $\gamma \in X$ があるため、$f(\gamma) \in X$ になります。したがって、$y \subseteq X$ および $X$ は推移的です。

推移集合の崩壊が恒等式です。 @thm:gchl-condensation、$X = L_\beta$ による。ここで、$\beta$ は、$|X| = \aleph_1$ 以降の $\omega_1 < \beta < \omega_2$ の極限順序数です。崩壊では、$\omega_1$ も $\omega_1$ のサブセット $A \in X$ も移動しません。
:::

::: solution exr:gchl-subsets-omega-one
$\mathbf{L}$ には GCH (@thm:gchl-gch) があります。つまり、$2^{\aleph_1} = \aleph_2$、そして $\mathbf{L}$ には、$\omega_2$ から $\omega_1$ のサブセットのセットへの全単射があります。関数の数は $\aleph_1^{\aleph_1} = 2^{\aleph_1} = \aleph_2$ です。各関数は $\omega_1 \times \omega_1$ のサブセットであり、$\omega_1$ の各サブセットには特徴的な関数があります。
:::

::: solution exr:gchl-konig
無限のレベルでその上にノードがある場合、そのノードを *good* と呼びます。 $T_0$ は有限であり、各ノードは $T_0$ のノード以上です。したがって、1 つのノード $x_0 \in T_0$ が適しています。 $x_n \in T_n$ が良好な場合、$n + 1$ レベルには有限数の後続ノードがあり、$x_n$ より上の各ノードはそれらの 1 つ以上になります。だから、そのうちの一つでいいのです。 $x_{n + 1}$ をこのノードとします。セットの$\{x_0, x_1, \dots\}$は各レベルを満たすチェーンです。

高さ $\omega_1$ の場合、$x_n$ から $x_{n+1}$ へのステップは引き続き機能します。数え切れないほど多くのノードの 1 つの上に数え切れないほど多くのノードがあります。しかし、レベル $\omega$ にはチェーン $x_0 <_T x_1 <_T \dots$ があり、それらすべての上にノードがある必要はありません。証明は限界ステップで失敗します。
:::

::: solution exr:gchl-l-omega-one
$\omega_1$ は正則で不可算であるため、べき集合公理と $\mathbf{V} = \mathbf{L}$ を除く ZF のすべての公理は $L_{\omega_1}$ (@prop:cstr-l-kappa) で真になります。選択: 空ではないセットのセット $F \in L_{\omega_1}$ の場合、$<_{\mathbf{L}}$ の最初の要素を取る関数は、$L_{\omega_1}$ で定義できます。これは、$\vartheta$ で順序が定義されるためです。 $L_{\omega_1}$に置き換えると$L_{\omega_1}$の要素となります。

累乗集合の公理は偽です。 @lem:gchl-subsets により、$\omega$ のすべてのサブセットが $L_{\omega_1}$ に含まれます。これらすべてを要素として含むセット $p \in L_{\omega_1}$ は数えられません。ただし、$p$ は可算ステージのサブセットです。

各 $x \in L_{\omega_1}$ は数えられます。 $\omega$ から $x \ne \emptyset$ への関数は $H(\omega_1) = L_{\omega_1}$ にあります。したがって、「各セットは数えられる」は $L_{\omega_1}$ に当てはまります。
:::

::: solution exr:gchl-reals-order-type
$x$ を実数とします。可算 $\alpha$ (@lem:gchl-subsets) の場合は $L_\alpha$ にあります。 $z <_{\mathbf{L}} x$ はすべて $L_\alpha$ に含まれるため、数え切れないほど多くなります。したがって、$(\mathcal{P}(\omega), <_{\mathbf{L}})$ の各適切な初期セグメントは数えられ、その型は最大でも $\omega_1$ です。 $\mathcal{P}(\omega)$ は不可算なので、型は $\omega_1$ になります。同じ引数により、$L_{\omega_1}$ のタイプ $\omega_1$ が与えられます。 $\mathcal{P}(\omega_1) \subseteq L_{\omega_2}$ の場合、各適切な初期セグメントには最大でも $\aleph_1$ 要素が含まれ、セット全体には $\aleph_2$ が含まれます。つまり、タイプは$\omega_2$です。
:::

::: solution exr:gchl-diamond-functions
$h$ を $\omega_1 \times \omega_1$ から $\omega_1$ への全単射とし、$(A_\alpha)$ をダイヤモンド シーケンスとします。 $E$ を、極限順序数 $\alpha < \omega_1$ と $h[\alpha \times \alpha] = \alpha$ のセットとします。これはクラブです。閉じられており、各 $\gamma_0$ の上に、$h[\gamma_n \times \gamma_n] \subseteq \gamma_{n+1}$ および $h^{-1}[\gamma_n] \subseteq \gamma_{n+1} \times \gamma_{n+1}$ を含むシーケンス $\gamma_0 < \gamma_1 < \dots$ の最高値としての要素が見つかります。

$h^{-1}[A_\alpha]$ が $\alpha$ から $\alpha$ までの関数である場合、$f_\alpha$ をこの関数とします。そうでない場合は、$f_\alpha$ を定数関数 $0$ ($\alpha = 0$ の空関数) とします。

$f : \omega_1 \to \omega_1$ とし、$A = h[f]$ とします。ここで、$f$ はペアのセットです。 $\alpha \in E$と$f[\alpha] \subseteq \alpha$のセット$E'$も同様の方法でクラブとなります。 $\alpha \in E'$ には、$f \cap (\alpha \times \alpha) = f \restriction \alpha$ と $A \cap \alpha = h[f \restriction \alpha]$ があります。 $\alpha \in E'$ と $A \cap \alpha = A_\alpha$ のセットは、固定セットとクラブの交差点として固定されています。これらの $\alpha$ には $h^{-1}[A_\alpha] = f \restriction \alpha$ があるため、$f_\alpha = f \restriction \alpha$ になります。
:::

::: solution exr:gchl-diamond-injection
$i(x)$ を $\alpha \ge \omega$ と $A_\alpha = x$ の最小値とします。 @prop:gchl-diamond-chの証明で存在します。 $i(x) = i(y) = \alpha$の場合は$x = A_\alpha = y$。したがって、$i$ は注射です。

$x \subseteq \omega$ にしましょう。セット $\{\alpha : x \cap \alpha = A_\alpha\}$ は静止しており、クラブ $\{\alpha : \alpha \ge \omega\}$ との交差点も静止しています。 $\alpha \ge \omega$ には $x \cap \alpha = x$ があります。したがって、$S_x = \{\alpha \ge \omega : A_\alpha = x\}$ は静止しています。 $x \ne y$ の場合、セット $S_x$ と $S_y$ は互いに素です。そのうちの$2^{\aleph_0} = \aleph_1$があります。
:::

::: solution exr:gchl-suslin-is-aronszajn
レベルはアンチチェーンです。$x <_T y$ の場合、$x$ より下のノードは $y$ より下のノードの適切な初期セグメントであるため、高さが異なります。 Suslin ツリーでは、各アンチチェーンが数えられるため、レベルも数えられます。アロンザイン ツリーのその他の条件は、サスリン ツリーの定義の一部です。

$T$ に高さ $\omega_1$ と可算レベルを持たせます。 cofinal ブランチには $\aleph_1$ レベルのそれぞれに 1 つのノードがあるため、数えることはできません。逆に、$B$ を数えられないチェーンとします。 $B$ のノードの下にすべてのノードを追加します。結果の $B'$ はチェーンです。$u \le_T x$ と $v \le_T y$ を $x, y \in B$ と $x \le_T y$ にします。次に、$u$ と $v$ は両方とも $y$ 以下であるため、比較可能です。各レベルには $B$ のノードが最大 1 つ含まれるため、$B$ のノードの高さは $\omega_1$ では制限されません。したがって、$B'$ は各レベルを満たします。レベルにはチェーンのノードが 1 つしかないため、$B'$ を含むチェーンにはそれ以上のノードはありません。したがって、$B'$ は cofinal ブランチです。
:::

::: solution exr:gchl-dense-orders
1. これはカントールの定理 (@thm:dfn-cantor または @exr:wo-embed-in-q) です。
2. $D$ を可算可能な密なサブセットとする。まず、$D$ とその次数が密であり、端点がないことを示します。 $d < d'$ が $D$ 内にある場合、$(d, d')$ は $K$ の空ではない開区間であるため、$D$ のポイントが含まれます。 $d \in D$の場合、$K$には$x < d$、$K$には$w < x$があり、$(w, d)$には$D$の点が含まれます。 $d$以降も同様です。したがって、パート 1 には同型 $f : D \to \mathbb{Q}$ があります。$x \in K$ の場合は、$F(x) = \sup \{f(d) : d \in D, \ d < x\}$ とします。 $D$ には $x$ より下と $x$ より上のポイントが含まれるため、これは実数です。 $x < y$の場合、$D \cap (x, y)$の中に$d < d'$、$F(x) \le f(d) < f(d') \le F(y)$があります。つまり$F$が増えています。 $r \in \mathbb{R}$にしましょう。セット $\{d \in D : f(d) < r\}$ は空ではなく、$K$ で制限されています。 $K$ は完全なので、最小上限 $x$ および $F(x) = r$ があります。したがって、$F$ は同型写像です。
3. $\mathbb{R} \setminus \{0\}$ は密で端点がなく、$0$ とは異なる有理数は可算可能な密な部分集合です。可算ではないため、$\mathbb{Q}$ と同型ではありません。負の数値には上限があり、最小値はないため、$\mathbb{R}$ と同型ではありません。
:::

::: solution exr:gchl-special
$s \subset t$ をノード、$s \in T_\alpha$、$\alpha > 0$ とします。この場合、$t$ の値は $t(\alpha)$ になります。 $\sup s < \sup t$を表示します。関数 $s$ および $s^\frown t(\alpha) = t \restriction (\alpha + 1)$ は、条件 (b) により $T$ になります。後続ステップの定義によると、$t(\alpha) > \sup s$。ということで$\sup s < t(\alpha) \le \sup t$。

それぞれの有理数 $q$ に対して、$A_q = \{s \in T : s \ne \emptyset, \ \sup s = q\}$ とします。 2 つの異なる比較可能なノードは異なる最高値を持っているため、$A_q$ はアンチチェーンです。条件 (a) により、各ノード $s \ne \emptyset$ はどこかの $A_q$ に属します。したがって、$T$ は、セット $A_q$ とアンチチェーン $\{\emptyset\}$ の和集合です。
:::

::: solution exr:gchl-union-antichains
$T = \bigcup_n A_n$ をアンチチェーン付き $A_n$ にします。チェーンには各 $A_n$ に最大 1 つのノードがあるため、数えることができます。 $\omega_1$ の下の各 $\aleph_1$ レベルは空ではないため、ツリー $T$ は数えられません。したがって、数えられるほど多くのセット $A_n$ のうちの 1 つは数えられません。これは数えられないアンチチェーンであり、$T$ は Suslin ツリーではありません。
:::

::: solution exr:gchl-first-sixteen
コードは$0, 1, 2, 3, 4, 8, 5, 9, 6, 10, 12, 7, 11, 13, 14, 15$です。手動: $L_2$ の順序は $0, 1$ です。 $L_2$ に対して、式 $E_1$ は、コード 2 の $\{0\} = 1$ (古い) および $\{1\}$ を与え、$E_2$ は、コード 3 を持つ $\{0, 1\}$ を与えます。 $L_3 = \{0, 1, \{1\}, 2\}$ に対して、式 $E_1$ は、コード $2^2 = 4$ および $2^3 = 8$ を持つ新しいセットを与えます。次に、$E_2$ とパラメータ $(0, 1)$ は古いセットを与え、$(0, \{1\})$ ではコード $1 + 4 = 5$、$(0, 2)$ ではコード $1 + 8 = 9$ を与えます。

ここで、$x_1 \in x_0$ を最初の式とします。 $L_2$ に対して、パラメータ $0$ は $\{b \in L_2 : 0 \in b\} = \{1\}$ を与えます。したがって、$\{1\}$ は $L_3$ の最初の新しいセットであり、$L_3$ の順序は変わりません。 $L_3$ に対して、パラメータ $0$ はコード $2 + 8 = 10$ を持つ $\{b \in L_3 : 0 \in b\} = \{1, 2\}$ を与えます。したがって、コード 10 のセットは、$L_4$ の最初の新しいセットです。
:::

::: solution exr:gchl-guesses-lean
```lean
import Mathlib

open Cardinal

example (I : Type) (hI : #I = ℵ₁) (A : I → Set ℕ) (h : ∀ x : Set ℕ, ∃ i, A i = x) :
    (𝔠 : Cardinal.{0}) = ℵ₁ := by
  apply le_antisymm
  · have h1 : #(Set ℕ) ≤ #I := mk_le_of_surjective h
    rwa [mk_set, mk_nat, two_power_aleph0, hI] at h1
  · rw [← succ_aleph0]
    exact Order.succ_le_of_lt aleph0_lt_continuum
```
前半では、`I` からの全射関数が $2^{\aleph_0} \le |I|$ を与えることを使用します。後半はカントールの定理 $\aleph_0 < \mathfrak{c}$ なので、$\aleph_0$ の後継はせいぜい $\mathfrak{c}$ です。
:::

::: solution exr:gchl-omega-one-inaccessible
モデル $\mathbf{L}[a]$ を使用します。 $\omega_1$ は $\mathbf{V}$ では正則で不可算であるため、@prop:gchl-inaccessible の証明により、$\mathbf{L}[a]$ では正則で不可算基数になります。

*そこの後継基数です。 * $\omega_1$ が $\mathbf{L}[a]$ の極限基数であるとします。セット $a$ は $\omega_1$ のサブセットであるため、$\mathbf{L}[a]$ (@thm:gchl-l-of-a) では GCH が true になります。次に、$\mathbf{L}[a]$ の無限基数 $\mu < \omega_1$ ごとに、モデルは $2^\mu = \mu^+ < \omega_1$ と表示します。したがって、$\omega_1$ は強力な制限であり、$\mathbf{L}[a]$ ではアクセスできません。これは仮説に矛盾します。つまり、$\mathbf{L}[a]$ の無限基数 $\mu$ に対する $\omega_1 = (\mu^+)^{\mathbf{L}[a]}$ です。

*実際の $b$。* 順序数 $\mu$ は $\omega_1$ より小さいため、$\mathbf{V}$ で数えられます。 @ex:gchl-omega-one-la と同様に、$c$ を含む各内部モデルで $\mu$ が数えられるような実際の $c$ が存在します。 $b = \{2n : n \in a\} \cup \{2n + 1 : n \in c\}$にしましょう。次に、$a, c \in \mathbf{L}[b]$、$\mathbf{L}[a] \subseteq \mathbf{L}[b]$ by @thm:cstr-l-of-a。

*終わり* $\gamma < \omega_1$ を無限順序数とする。 $\mathbf{L}[a]$ には、$\omega_1$ が $\mu$ の次の基数であるため、$\mu$ から $\gamma$ への関数があります。この機能は$\mathbf{L}[b]$にもあります。そして、$\mathbf{L}[b]$ には、$\omega$ から $\mu$ への機能があります。この構成は、$\gamma$ が $\mathbf{L}[b]$ で可算であることを示しています。ということで$\omega_1^{\mathbf{L}[b]} \ge \omega_1$。もう一方の不等式は常に真です。
:::

::: solution exr:gchl-diamond-stationary
@thm:gchl-diamond の再帰によって $s(\alpha) = (A_\alpha, C_\alpha)$ を定義します。ただし、プロパティ $P$ に 1 つの変更を加えます。つまり、各 $\gamma \in C \cap S$ の $A \cap \gamma \ne A_\gamma$ の場合、セット $A$ は $C$ でエスケープします。すべての $\alpha < \omega_1$ に対して再帰を使用し、$\alpha \in S$ に対して推測を保持します。プロパティ $P$ と再帰にはパラメータ $S$ が含まれるようになりました。可算$\alpha$では$S \cap \alpha$のみが使用されます。

いくつかの $A \subseteq \omega_1$ が、静止していない $\alpha \in S$ のセットでのみキャッチされるとします。次に、$(A, C)$ とクラブ $C$ のペアがあり、それぞれの $\gamma \in C \cap S$ に対して $A \cap \gamma \ne A_\gamma$ になります。最初のものを取ります。前と同様に、$S$ から $L_{\omega_2}$ に $s$、$A$、$C$ を定義できます。

*$S$ の場所のサブモデル。* $\mathbf{V} = \mathbf{L}$ として、$L_{\omega_2} = H(\omega_2)$ があります。 @prop:absm-submodels のパート 3 により、$S \in X$ を含む可算 $X \preccurlyeq L_{\omega_2}$ の順序数 $X \cap \omega_1$ にはクラブが含まれます。セットの$S$は固定なので、$\alpha = X \cap \omega_1 \in S$を備えた$X$などがあります。

*終わり* $\pi : X \to L_\beta$を崩壊とする。次に、$\pi(S) = S \cap \alpha$、$\pi(A) = A \cap \alpha$、$\pi(C) = C \cap \alpha$、$\pi(s) = s \restriction \alpha$。 @thm:gchl-diamond の証明と同様に、$(A \cap \alpha, C \cap \alpha)$ は、$S \cap \alpha$ を持つプロパティ $P$ の場合、$\alpha$ 以下にエスケープする最初のペアです。ということで$A_\alpha = A \cap \alpha$。 $\alpha \in C$ は、$C$ が $\alpha$ で閉じられており、制限されていないためです。つまり、$\alpha \in C \cap S$、および$A \cap \alpha \ne A_\alpha$です。これは矛盾です。
:::

::: solution exr:gchl-rigid-suslin
$(A_\alpha)$ をダイヤモンド列とし、$(f_\alpha)$ を @exr:gchl-diamond-functions の関数列とします。 $f_\alpha$ は $T \restriction \alpha$ の自己同型であり、恒等ではありません。他の $\alpha$ については何も変わりません。

*変更された制限ステップ。* $x$ を $f_\alpha(x) \ne x$ を持つノードとする。古い証明と同様に、$T \restriction \alpha$ から $x$ までの cofinal ブランチ $b$ を選択します。シーリングケースには$A_\alpha$のエレメントが入っています。セット $b' = f_\alpha[b]$ も cofinal ブランチです。自己同型は高さを維持するため、$x$ と $f_\alpha(x)$ は同じ高さの異なるノードになります。つまり$b' \ne b$。

各ノード $y$ に対して、シーリング ケース内の $A_\alpha$ の要素と $b_y \ne b'$ を含む、共終分岐 $b_y$ から $y$ を選択します。これは可能です。古い証明では、$y$ 以上のノード $y_0$ から開始します。このノードには 2 つの異なる直接後続ノードがあり、そのうちの 1 つが $b'$ にあります。もう一つから続けます。 $T_\alpha$ のノードをブランチ $b_y$ と $b$ 上に置きます。この場合、ノードは $b$ の上にあり、ノードは $b'$ の上にありません。条件 (E) と以前と同様のシール作業。つまり、$T$ は Suslin ツリーです。

*$T$ は剛体です。* $F$ を、ある $x$ に対する $F(x) \ne x$ による $T$ の自己同型とする。ノードは可算順序数であるため、$F$ は $\omega_1$ から $\omega_1$ までの関数です。 $\alpha > x$と$\omega \cdot \alpha = \alpha$のセットはクラブです。したがって、$f_\alpha = F \restriction \alpha$を備えたそのような$\alpha$があります。 $T \restriction \alpha = \alpha$と$F$は高さを保っているので、$f_\alpha$は$T \restriction \alpha$の自己同型であり、同一性ではありません。このステップでは、ノード $z \in T_\alpha$ がブランチ $b$ の上に配置されました。 $F(z)$ の下のノードは $F[b] = b'$ の要素であり、$F(z)$ の高さは $\alpha$ です。ただし、高さ $\alpha$ のノードは $b'$ を超えません。これは矛盾です。
:::

::: solution exr:gchl-kurepa
1. @exr:gchl-l-omega-one の解と同様、$L_{\omega_1}$ のすべての要素は可算です。 $\alpha + 1 \subseteq X$ で可算 $X \preccurlyeq L_{\omega_1}$ を取得します。セクション 3.3 のチェックの質問 3 により、可算 $\gamma$ の場合は $X = L_\gamma$、および $\gamma > \alpha$ になります。つまり、そのような $\gamma$ があり、少なくとも 1 つは存在します。 $\alpha \le \alpha'$ は $f(\alpha) \le f(\alpha')$ であることに注意してください。

2. $(\alpha, y) \in T$を$y = B \cap \alpha$にしましょう。 $(\alpha, y)$ 以下の要素は、$(\xi, B \cap \xi)$ と $\xi \le \alpha$ のペアです。順序数 $\xi$ と同様に、それらは適切に順序付けされています。したがって、$T$ は木であり、$(\alpha, y)$ の高さは $\alpha$ です。 $\emptyset \in \mathcal{F}$ と同様に、$\omega_1$ より下のレベルは空ではありません。 $\alpha$ のレベルは $\{\alpha\} \times L_{f(\alpha)}$ に含まれるため、可算です。 $B \in \mathcal{F}$の場合、セットの$\{(\alpha, B \cap \alpha) : \alpha < \omega_1\}$は各レベルを満たすチェーンです。 $B \ne B'$ の場合、一部の $\alpha$ では $B \cap \alpha \ne B' \cap \alpha$ となるため、分岐が異なります。

3. $L_{\omega_1}$ はそこで定義できる $L_{\omega_2}$ の要素であり、関数 $f$ も同様です。 $\omega_1$ のすべてのサブセットは $L_{\omega_2}$ にあります。したがって、$\mathcal{F}$ は $L_{\omega_2}$ で定義できます。 $\omega_1$ のサブセットのリスト $(B_\xi : \xi < \omega_1)$ は、推移閉包が最大で $\aleph_1$ 要素を持つセットです。つまり、$H(\omega_2) = L_{\omega_2}$にあります。 $\mathcal{F}$ のすべての要素の最初のリストは、順序がそこで定義できるため、パラメータなしで $L_{\omega_2}$ で定義できます。つまり、$X \preccurlyeq L_{\omega_2}$ごとにあります。

4. セット $Y$ をサブセットとして含む最小の基本サブモデルは、$Y$ のパラメーターを使用して $L_{\omega_2}$ で定義できるすべての要素のセットです。 Tarski と Vaught のテストによれば、これは基本的なサブモデルです。$\exists y\, \varphi$ には最初の証人がおり、この証人は定義可能です。 $Y$ が可算であれば、可算です。したがって、$X_\nu$ は存在し、数えることができ、シーケンス $(\alpha_\nu)$ は厳密に増加し、連続的です。 $\alpha_\nu \notin B_\nu$ の場合に限り、$\alpha_\nu \in B$ があります。つまり、$\nu < \omega_1$ ごとに $B \ne B_\nu$ になります。

5. $\alpha = \alpha_\nu$ と $\gamma = f(\alpha)$ とします。 $\pi : X_\nu \to L_\beta$を崩壊とします。 @ex:gchl-collapse-omega-two、$\pi(\omega_1) = \alpha$、$L_\beta$ により、「$\alpha$ は不可算」を満たします。 $L_{\omega_1}$ では各セットは数えられ、$L_\gamma \preccurlyeq L_{\omega_1}$ では $\alpha \in L_\gamma$ になります。したがって、$L_\gamma$ には、$\omega$ から $\alpha$ への関数が含まれています。 $\gamma \le \beta$ の場合、この関数は $L_\beta$ にあります。つまり、$\beta < \gamma$、および$L_\beta \in L_\gamma$です。

$\eta < \nu$ には $X_\eta \preccurlyeq X_\nu$ があります。したがって、$X_\eta$ は $X_\nu$ 内で記述することができます。 $X_0$ は $X_\nu$ の最小の基本サブモデルであり、$X_{\eta + 1}$ は $X_\eta \cup \{\alpha_\eta\}$ を含む最小のサブモデルであり、限界には共用体があります。 $\pi$ は同型であるため、集合 $\pi[X_\eta]$ は $L_\beta$ 内でも同様に記述されます。 $\alpha$ より下の順序数の場合、マップ $\pi$ が単位となるため、$\pi[X_\eta] \cap \alpha = \alpha_\eta$ になります。したがって、シーケンス $(\alpha_\eta : \eta < \nu)$ は、$L_\beta$ の満足度を使用する、集合 $L_\beta$ と順序数 $\nu$ からの再帰によって与えられます。この再帰は $L_{\omega_1}$ で実行でき、べき乗集合公理を持たない ZF の公理が真になります。したがって、シーケンスは $L_\beta$ および $\nu$ から $L_{\omega_1}$ で定義できます。 $L_\beta, \nu \in L_\gamma$ および $L_\gamma \preccurlyeq L_{\omega_1}$ と同様に、シーケンスは $L_\gamma$ になります。 (ここでは$\nu \le \alpha_\nu = \alpha$です。)

パート 3 までに、リストは $X_\nu$ にあります。 @eq:gchl-restrict と同様に、そのイメージは $(B_\xi \cap \alpha : \xi < \alpha)$ であり、$L_\beta \subseteq L_\gamma$ にあります。 $\eta < \nu$の場合は$\eta \le \alpha_\eta < \alpha$があります。したがって、$B \cap \alpha = \{\alpha_\eta : \eta < \nu, \ \alpha_\eta \notin B_\eta \cap \alpha\}$ は 2 つの要素から $L_\gamma$ で定義できます。 $L_\gamma$ では分離が成り立つため、$B \cap \alpha \in L_\gamma$ が得られます。

6. $\alpha < \omega_1$ にしましょう。 $\alpha \le \alpha_0$の場合は$B \cap \alpha = \emptyset$。一部の $\nu$ に対して $\alpha = \alpha_\nu$ の場合、パート 5 を使用します。その他すべてのケースでは、シーケンスが連続的で制限がないため、$\nu$ と $\alpha_\nu < \alpha < \alpha_{\nu + 1}$ が存在します。その場合、$B \cap \alpha$ は $B \cap \alpha_\nu$ または $(B \cap \alpha_\nu) \cup \{\alpha_\nu\}$ になります。パート 5 では、両方のセットが $L_{f(\alpha_\nu)} \subseteq L_{f(\alpha)}$ になります。ということで$B \in \mathcal{F}$。しかし、パート 4 の時点では、$B$ は $\mathcal{F}$ のすべての要素のリストに含まれていません。これは矛盾です。つまり、$\mathcal{F}$ には少なくとも $\aleph_2$ 要素があり、$T$ はクレパ ツリーになります。
:::
