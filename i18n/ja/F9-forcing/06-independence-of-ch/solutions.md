---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:cnch-opening
1. 正確に 1 つ: $((1, 1), 1)$ ペアを追加します。列 $0$ では、両方の行が決定され、一致します。列 $2$ では両方の場所が空であり、1 つの新しいペアには違いがありません。
2. $s$ を有限数列とする。 $M$ には、一部の $\alpha < \kappa$ がすべての $i < |s|$ について $p(\alpha, i) = s(i)$ を満たす条件の集合 $p$ があります。与えられた条件で空の行に $s$ を書き込むことができるため、これは密です。したがって、$G$ はそれを満たします。
3. たとえば、「$(g(0, 0), g(0, 1))$ というペアは何ですか?」 4 つの条件は、$\{((0, 0), i), ((0, 1), j)\}$ と $i, j \in \{0, 1\}$ です。
4. 1 番目と 3 番目は真実です。 1 つ目は、$M$ で数えられる順序数は $M[G]$ でも数えられるため、$\omega_1^{M[G]}$ は小さくありません。 3 番目の場合、$\omega_2^M$ は可算集合 $M$ のサブセットです。 $\operatorname{Fn}(\omega, \omega_1^M)$ の 2 番目は false です。
:::

::: answer chk:cnch-delta-system
1. セット $\{1, 2, 3\}, \{1, 5, 6\}, \{1, 7, 8\}$ は、ルート $\{1\}$ を持つ Δ システムを形成します。 $\{1, 2, 3\}$ の代わりに、$\{1, 2, 4\}$ または $\{1, 3, 4\}$ を使用することもできます。
2. $\alpha = \omega^2 \cdot \gamma$ を $\gamma < \omega_1$ と組み合わせてください。 $\alpha < \beta$ が 2 つである場合、$\alpha + \omega < \beta$、つまり $B_\alpha \cap B_\beta = \emptyset$ になります。ルートは空です。各点は可算数のセットにのみ含まれるため、この族の不可算Δシステムは空ではないルートを持ちません。
3. 文では、「$R$ から $J$ までの可算数の関数しかありません」。
4. $J = \omega$ は可算であるため、最初のものにはそれがあります。 2 番目のものには、命題のパート 2 によって、それがありません。 $I = 3$ が有限であることは役に立ちません。
:::

::: answer chk:cnch-cardinals
1. $F(2) = \{1\}$。$p$ が行 $2$ の最初の 2 つのエントリを決定するためです。 $F(5) = \{0, 1, 2, 3\}$。最初の $1$ は列 $3$ またはその前にあるためです。
2. 条件の選択では$q_b$。この定理では、可算集合の可算和集合が可算であることも使用します。
3. セット $F(a)$ には、$M$ 内に最大でも $\aleph_1$ 要素があります。 $\kappa = \omega_1^M$ の場合、サイズ $\aleph_1$ の $\omega_1$ のサブセットは無制限である可能性があるため、ステップ 1 は失敗します。 $\kappa = \omega_2^M$ の場合は機能します。サイズ $\aleph_1$ のセットは、通常の基数 $\omega_2$ で制限されます。したがって、このポーズセットは $\omega_2^M$ とすべてのより大きな枢機卿を保存します。
4. いいえ。$X \in M[G]$ を順序数 $\beta \in M$ に対する関数 $f: \omega \to \beta$ の範囲とします。補題により、$X \subseteq \bigcup_n F(n)$。このセットは $M$ であり、$M$ で数えられます。
:::

::: answer chk:cnch-theorem
1. $M[G]$ は $M$ と同じ基数を持つ ZFC のモデルであり、その中で $2^{\aleph_0} \ge \aleph_2$ が真になります。 $M$ の $\aleph_7$ 実数がまだ存在するため、$2^{\aleph_0} \ge \aleph_7$ さえも true です。したがって、$M$ と同様に、$M[G]$ でも CH は false になります。
2. それには、相対化と絶対性 (セクション 1.2 ～ 1.5)、可算推移モデル (セクション 1.7)、およびポセットと汎用フィルター (第 4 章) が必要です。また、名前、強制法定理、一貫性へのステップ (第 5 章)、およびセクション 6.1 から 6.3 も必要です。第 2 章と第 3 章は必要ありません。モデル $\mathbf{L}$ は残りの半分にのみ使用されます。
3. $M[G]$ の実数は、$M[G]$ の外部に実数のリストがあるため、数えることができます。文 $2^{\aleph_0} \ge \aleph_2$ は、$M[G]$ 自体に長さ $\omega_1$ の実数のリストが含まれていないことを示しています。
4. それらは同じではありません。 「CH または $\neg$CH」は論理的真理であるため、2 番目の条件は true です。 ZF が一貫している場合、最初の値は @thm:cnch-independence により false になります。
:::

::: answer chk:cnch-value
1. $\kappa = \omega_9^M$ 行を取得します。 $M$ には $\aleph_5^{\aleph_0} = (2^{\aleph_0})^{\aleph_0} = \aleph_5$ があります。ハウスドルフの公式では $\aleph_6^{\aleph_0} = \aleph_6 \cdot \aleph_5 = \aleph_6$ が得られ、さらに 3 つのステップを経ると $\aleph_9^{\aleph_0} = \aleph_9$ になります。
2. ポセットは可算であるため、アンチチェーンは最大 $2^{\aleph_0} = \aleph_1$ 個あり、ナイス ネームは最大 $\aleph_1^{\aleph_0} = \aleph_1$ 個あります。 $M$ の $x \subseteq \omega$ の $\check{x}$ という名前は素晴らしいので、正確には $\aleph_1$ があります。つまり拡張子は$2^{\aleph_0} = \aleph_1$です。
3. $\aleph_{\omega_1}$ にはコファイナリティ $\omega_1$ があり、$\aleph_{\omega_1 + 1}$ は通常です。どちらも可能です。 $\aleph_{\omega + \omega}$ と $\aleph_{\omega_1 + \omega}$ にはコファイナリティ $\omega$ があり、それらは不可能です。
4. アンチチェーンのカウントでは、$\mathbb{P}$ の可算サブセットは関数 $\omega \to \mathbb{P}$ の範囲です。 ccc がなければ、アンチチェーンが最大でも $2^\kappa$ 存在することだけがわかり、連続体のバインドされた $2^\kappa$ が得られます。これは$\kappa$よりも大きいです。
:::

::: answer chk:cnch-force-ch
1. 関数 $g_\alpha$ は $M[G]$ の実数なので、パート 1 で $M$ にあります。直接: $\omega \cdot \alpha + n$ と $n \in \omega$ のすべての場所を決定する条件のセットが密であり、$G$ がそれを満たします。このような箇所の状態の部分が$M$にあります。
2. $p_\beta$ を、$\beta < \omega_1$ の定数値 $0$ を持つ $\beta$ 上の関数とします。一般的な拡張子のドメインは $\omega_1$ ですが、これは $M$ では数えられません。
3. 条件は、$\omega_1$ から $2$ までの可算サブセットの関数です。これは、$\omega_1 \times 2$ の可算サブセットです。したがって、最大でも $\aleph_1^{\aleph_0} = \aleph_1$ の条件が存在し、正確には $\aleph_1$ になります。
4. シーケンス $(p_n)$ と値 $a_n$ を選択できます。ただし、和集合 $\bigcup_n p_n$ は無限の領域を持つことができ、その場合は条件ではありません。
:::

::: answer chk:cnch-cohen-reals
1. 1 つ目と 3 つ目は細い木です。$s$ から $s1111$、または $s11$ に進みます。 2 番目はツリーですが、$0$ のすべての拡張機能が含まれているため、薄くはありません。
2. $c'$ の場合ははい。 $T \in M$を薄くします。条件は、$c'$ の有限個のエントリを決定します。これらのエントリをシーケンス $t \notin T$ に拡張し、偶数の位置に $t$ を書き込みます。したがって、密度では$c' \notin [T]$になります。 $c''$ はいいえ: $0$ をすべての奇妙な位置に持つシーケンスは、$M$ の細いツリーを形成し、$c''$ はその枝です。
3. メジャーは $2^{-6}$ です。 $I_5$ の前に $0 + 1 + 2 + 3 + 4 + 5 = 15$ の場所があるため、証明では $2^{15} = 32768$ を使用して、$|s| = 21$ で $N_s$ を設定します。
4. $h(n) = \max(h_1(n), h_2(n))$ にしましょう。この機能は$M[c]$にあります。 @prop:cnch-no-dominating のパート 2 によって、$M$ のすべての機能が支配されるわけではありません。したがって、いくつかの $f \in M$ は、無限に多くの $n$ に対して $f(n) > h(n)$ を満たします。
:::

::: answer chk:cnch-symmetric
1. $\pi(q) = \{((1, 0), 1), ((0, 0), 0), ((2, 5), 1)\}$。 2 つの条件は $(0, 0)$ の場所で異なるため、互換性がありません。この証明では、$n$ を、$q$ の *空* である行 $n'$ とのみ交換します。
2. $\{2, 7\}$と$\{0, 1, 2\}$。 2 番目の名前の場合: $\{0, 1, 2\}$ をセットとして保持する順列は名前をそれ自体に移動しますが、$0$ を $3$ に送信する順列は移動しません。サポート $E$ は、各 $\pi \in \operatorname{fix}(E)$ がセット $\{0, 1, 2\}$ を維持するようなものでなければなりません。 $i \in \{0, 1, 2\}$ を $E$ にない数値とし、$E$ にない $k \ge 3$ をとります。 $i$と$k$の交換は$\operatorname{fix}(E)$にあり、名前が移動します。したがって、$E$ には 3 つすべてが含まれます。
3. 値はこのセットです。この名前にはサポートがありません。有限の $E$ ごとに、$E$ の外側に偶数と奇数があり、それらの交換によって名前が移動します。
4. いいえ。$\dot{a}_n \in \operatorname{dom}(\dot{A})$ という名前には、$\emptyset$ はサポートされていません。したがって、$\dot{A}$ にはサポートがありますが、*遺伝的に* 対称ではありません。
:::

::: answer chk:cnch-computing
1. 最初のペアは $\{1, 2\}, \{1, 3\}$ です。ルートは $\{1\}$ で、リスト $F_R$ には $\{1, 2\}, \{1, 3\}, \{1, 4\}$ が含まれます。それらの休符はバラバラです。
2. トリプル $035, 045, 125, 145, 235$ には休符 $03, 04, 12, 14, 23$ があります。これらはサイクル $0 - 3 - 2 - 1 - 4 - 0$ を形成します。
3. $(9^2 - 7^2) \cdot 3^2 = 32 \cdot 9 = 288$。
4. $2^m$。このような条件により、各列の両方のエントリが決定され、2 つのエントリは等しいことになります。列の 1 つのエントリが欠落している場合は、行が異なるようにそのエントリを選択できます。
:::

## 演習

::: solution exr:cnch-chain
セット $\{1, 2\}, \{3, 4\}, \{5, 6\}$ はペアごとに素です。したがって、それらは空のルートを持つΔシステムを形成します。

3 つのメンバーを持つシステムのルートは空でないことはできません。ルートの点はすべてのメンバー内にあり、各点は 7 つのセットのうち最大 2 つのセット内にあります。したがって、このようなシステムのメンバーはペアごとに素であり、$k$ メンバーには $2k$ ポイントが必要です。 $8$ポイントがあるので、$k \le 4$。セット $\{1, 2\}, \{3, 4\}, \{5, 6\}, \{7, 8\}$ は、$4$ が可能であることを示しています。
:::

::: solution exr:cnch-countable-family
1. $B_n = \{0, \dots, n\}$ とし、$i < j < k$ とします。次に$B_i \cap B_j = B_i$と$B_j \cap B_k = B_j$。これらのセットは異なるため、3 つのセットはΔシステムではありません。
2. 「不可算」の代わりに「無限」を使用し、「可算」の代わりに「有限」を使用して、@lem:cnch-delta-system の証明を実行します。可能なサイズは$n + 1$のみです。したがって、無限に多くのセットが同じサイズを持ち、すべてのサイズが $n$ であると仮定できます。 $n$ では誘導を使用します。 $n = 0$ の場合は、$J = I$ を使用します。

$n > 0$ にしましょう。ある点 $x$ が無限に多くの $A_i$ 内にある場合、これらのセットから $x$ を取り出し、帰納法仮説を使用して、$x$ をルートに置きます。各ポイントが有限個の $A_i$ 内にのみ存在する場合は、$i_0, i_1, i_2, \dots$ を順番に選択します。集合 $A_{i_0} \cup \dots \cup A_{i_{k - 1}}$ は有限であるため、有限個の $A_i$ のみがそれを満たすことになります。したがって、$A_{i_k}$ がそれに素であるような $i_k$ が存在します。セット $A_{i_k}$ はペアごとに素で空ではなく、$J = \{i_k : k \in \omega\}$ は無限です。

境界は最初のステップで使用されます。有限集合の有限和集合は有限です。すべてのサイズが可能な場合は、パート 1 のように、各サイズは 1 回だけ発生します。
:::

::: solution exr:cnch-collapse-antichain
条件 $\{(0, \alpha)\}$ と $\alpha < \omega_1$ はペアとして互換性がなく、そのうちの $\aleph_1$ が存在します。

2 番目のアンチチェーンでは、$\{0, 1\}$ から $\omega_1$ までのすべての関数を取得します。つまり、$\{(0, \alpha), (1, \beta)\}$ と $\alpha, \beta < \omega_1$ の条件です。 2 つの異なるものは $0$ または $1$ で異なるため、互換性がありません。そのうちの$\aleph_1 \cdot \aleph_1 = \aleph_1$があります。アンチチェーンは最大です。各条件 $p$ は、$\{0, 1\} \subseteq \operatorname{dom}(q)$ を使用して条件 $q$ に拡張でき、$q$ は $q \restriction \{0, 1\}$ を拡張します。つまり$p$はメンバーと互換性があります。

条件は、$\omega \times \omega_1$ の有限のサブセットです。このセットのサイズは $\aleph_1$ で、有限サブセットは $\aleph_1$ あります。したがって、ポーズセット全体のサイズは $\aleph_1$ になります。
:::

::: solution exr:cnch-aleph-three
基数 $\omega_3^M$ は $M$ で正規であるため、その共終性は数えられず、GCH は $M$ で $\aleph_3^{\aleph_0} = \aleph_3$ を与えます (@prop:cof-gch-powers のパート 3)。 @thm:cnch-continuum、$2^{\aleph_0} = \aleph_3$による$M[G]$。

$M$ では、$\omega_1$ と $M$ の実数のセットの間に全単射があります。 $M[G]$にありますが、そこは$\omega_1$も同じです。したがって、正確に $M[G]$ の $\aleph_1$ 実数は $M$ になります。 $\aleph_2$ 以下のみが $M$ に存在しない場合、$M[G]$ の実数は最大でも $\aleph_1 + \aleph_2 = \aleph_2$ になります。したがって、$\aleph_3$ の実数は $M$ にはありません。
:::

::: solution exr:cnch-power-omega-one
$M$ と $M[G]$ の基数は同じです。 @thm:cnch-continuum によって、$M[G]$ には $2^{\aleph_0} = \aleph_2$ が含まれるため、$2^{\aleph_1} \ge \aleph_2$ になります。

他の方向では、$M$ 内の $\omega_1$ のサブセットの素敵な名前をカウントします。 $\aleph_2$ 条件があり、各アンチチェーンは数えられます。したがって、アンチチェーンは最大でも $\aleph_2^{\aleph_0} = \aleph_2$ あります。 $\omega_1$ のサブセットの適切な名前は、長さ $\omega_1$ のアンチチェーンのシーケンスです。したがって、素敵な名前はせいぜい $\aleph_2^{\aleph_1}$ です。これは、$\aleph_1 < \operatorname{cf} \aleph_2$ 以降、@prop:cof-gch-powers のパート 3 による $\aleph_2$ です。 @prop:fnam-nice-names により、$M[G]$ 内の $\omega_1$ の各サブセットは、これらの名前のいずれかの値になります。名前のリストは $M$ にあるため、$M[G]$ には $\omega_2$ から $\mathcal{P}(\omega_1)$ へのマップがあります。

*$2^{\aleph_2}$ の値。* 同様に、$M$ の GCH による、$\omega_2$ のサブセットには最大でも $\aleph_2^{\aleph_2} = \aleph_3$ のナイスネームが存在します。したがって、$M[G]$ の $2^{\aleph_2} \le \aleph_3$、カントールの定理より $2^{\aleph_2} = \aleph_3$ となります。
:::

::: hint exr:cnch-aleph-omega-rows
$M[G]$ には $2^{\aleph_0} = (2^{\aleph_0})^{\aleph_0} \ge \kappa^{\aleph_0}$ があります。
:::

::: solution exr:cnch-aleph-omega-rows
1. $\mu$ を、$M$ が $\kappa^{\aleph_0}$ と呼ぶ基数とします。 $M$ と $M[G]$ ではカーディナルは同じです。

*最大 $\mu$。* $M$ には、$\kappa$ 条件、最大 $\mu$ アンチチェーン、および最大 $\mu^{\aleph_0} = \mu$ の $\omega$ のサブセットのナイスネームがあります。 $M[G]$の@thm:cnch-continuum、$2^{\aleph_0} \le \mu$の証明のように。

*少なくとも $\mu$。* 私たちは $M[G]$ で働いています。 @thm:cnch-not-ch、$2^{\aleph_0} \ge \kappa$ による。したがって、$2^{\aleph_0} = (2^{\aleph_0})^{\aleph_0} \ge \kappa^{\aleph_0}$、最後の力は $M[G]$ のものです。 $\omega$ から $\kappa$ までのすべての関数のセットには、$M$ にある関数が含まれており、これらは $\mu$ 個あります。ということで$\kappa^{\aleph_0} \ge \mu$。
2. パート 1 では、$M$ の $\aleph_\omega^{\aleph_0}$ を計算します。少なくとも $2^{\aleph_0} = \aleph_{\omega + 5}$ です。せいぜい$\aleph_{\omega + 5}^{\aleph_0} = (2^{\aleph_0})^{\aleph_0} = \aleph_{\omega + 5}$です。したがって、$M[G]$ の $2^{\aleph_0} = \aleph_{\omega + 5}$: 新しい行は連続体を変更しません。
:::

::: hint exr:cnch-perfect-set
条件 $\operatorname{Fn}(2^{< \omega}, 2^{< \omega})$ は、ツリー $2^{< \omega}$ の各ノードに有限ワードを書き込む関数 $d$ を与えます。分岐 $y$ に沿って単語を読み取り、その間に $y$ の数字を書き込みます。
:::

::: solution exr:cnch-perfect-set
*汎用関数 $d$。* $\mathbb{Q} = \operatorname{Fn}(2^{< \omega}, 2^{< \omega})$ とします。このポセットと $\operatorname{Fn}(\omega, 2)$ は $M$ で数えられ、両方の条件で 2 つの互換性のない拡張子があります。 $M$ に適用された @thm:fpos-countable-atomless により、両方のポーズセットに $\omega^{< \omega}$ が高密度に埋め込まれます。 @prop:fnam-dense-embedding を 2 回使用すると、$\mathbb{Q}$ には $M$ と $M[H] = M[c]$ よりも汎用的なフィルター $H$ があります。 $d = \bigcup H$にしましょう。 $2^{< \omega}$から$2^{< \omega}$までの機能です。

*ツリー。* $s \in 2^n$ の場合、$w(s)$ を有限単語とします。
$$ w(s) = d(\emptyset)\; s(0)\; d(s \restriction 1)\; s(1)\; d(s \restriction 2) \dots s(n - 1)\; d(s) . $$
$s \subseteq s'$の場合は$w(s) \subseteq w(s')$。 $w(s0)$ と $w(s1)$ という単語は $w(s)0$ と $w(s)1$ で始まるため、互換性がありません。 $T \in M[c]$ を、単語 $w(s)$ のすべての最初の部分のセットとする。これはツリーであり、その各要素はいくつかの $w(s)$ の初期部分であるため、$T$ には互換性のない拡張子 $w(s0)$ および $w(s1)$ があります。したがって、$T$は完璧です。

*支店* $x \in [T]$ にしましょう。各 $n$ について、1 つの $s \in 2^n$ に対する単語 $w(s)$ は、$x$ の最初の部分です。これを確認するには、$n$ で誘導を使用します。 $n = 0$ の場合は、$T$ の各長い要素が $d(\emptyset)$ で始まるため、true になります。 $w(s) \subseteq x$ と $s \in 2^n$ の場合、$w(s)i$ で始まる $T$ の各長い要素は $w(si)$ で始まるため、$x$ の次の桁 $i$ は $w(si) \subseteq x$ になります。

*各枝はコーエンの実数です。* $S \in M$ を細い木とします。 $D$ を、2 つのプロパティを持つ $n$ が存在する条件 $p \in \mathbb{Q}$ のセットとします。条件 $p$ は、最大 $n$ の長さのすべてのシーケンスで $d$ を決定し、$p$ が $s \in 2^n$ に対して与えるワード $w(s)$ はすべて $S$ の外にあります。 $D$のセットは$M$にあります。密度が高いことを示します。 $p$を条件とします。 $\operatorname{dom}(p)$ の各シーケンスの長さより大きい $n$ を選択してください。値 $\emptyset$ を使用して、$p$ を、定義されていない $n$ 未満の長さのすべてのシーケンスに拡張します。ここで、$2^n$ シーケンス $s \in 2^n$ のそれぞれについて、単語 $w(s)$ は最後の部分 $d(s)$ まで認識されます。 $S$は薄型なので、$w(s) \notin S$のような$d(s)$を選ぶこともできます。新品状態は$D$です。

したがって、$H$ は $D$ と一致します。この条件の数値を $n$ とします。各 $x \in [T]$ は、一部の $s \in 2^n$ および $w(s) \notin S$ については $w(s)$ で始まります。つまり$x \notin [S]$。これは各薄型 $S \in M$ に当てはまり、@thm:cnch-cohen-real によって $x$ は $M$ に対するコーエン実数になります。
:::

::: solution exr:cnch-null-sets
1. $T$ が薄いことがわかります。そうでない場合は、@lem:cnch-nowhere-dense の証明により、一部の $s$ の拡張子はすべて $T$ および $N_s \subseteq [T]$ に含まれます。次に、$N_s$ はメジャー ゼロを持ちます。マップ $x \mapsto \sum_n x(n) 2^{-n-1}$ は、$N_s$ を長さ $2^{-|s|}$ の閉じた区間に送信し、メジャー ゼロのセットをメジャー ゼロのセットに送信します。これは @thm:leb-interval-not-null と矛盾します。つまり、$T$は薄く、$c \notin [T]$は@thm:cnch-cohen-realです。
2. $I_n$ を @prop:cnch-ground-null の証明のブロックとする。 $Z_n$ を、すべての $k \in I_n$ に対する $x(k) = 0$ を含む $x \in 2^\omega$ のセットとし、次のようにします。
$$ H = \bigcap_m \bigcup_{n \ge m} Z_n . $$
集合 $Z_n$ は集合 $N_s$ の有限和集合であり、それらのメジャーの合計は $2^{-(n + 1)}$ になります。したがって、$\bigcup_{n \ge m} Z_n$ は、合計 $2^{-m}$ を含むセット $N_s$ によってカバーされ、$H$ はメジャー ゼロを持ちます。メンバー $m$ がこれらの有限単語 $s$ のリストであるシーケンスは、$M$ 内に定義されているため、そこにあります。これがコードです。ここで、$c \in H$: 各 $m$ について、すべての $k \in I_n$、一部の $n \ge m$ について、$p(k) = 0$ を含む条件 $p$ のセットは、密であり、$M$ 内にあります。

したがって、「$M$ のコードを使用した null セットがない」は、Cohen 実数では false になります。この他のプロパティを持つ実数は、$M$ 上の *ランダム実数* と呼ばれます。それらは別のポーズから来ています。
:::

::: solution exr:cnch-ch-stays
$M$ の全単射 $\omega \times \omega \to \omega$ は、$M$ の $\operatorname{Fn}(\omega \times \omega, 2)$ と $\operatorname{Fn}(\omega, 2)$ の間の同型写像を与えます。したがって、$M[c]$ は、@exr:cnch-aleph-omega-rows と $\kappa = \omega$ のような拡張子です。この演習のパート 1 では、$M[c]$ の $2^{\aleph_0}$ は、$M$ が $\aleph_0^{\aleph_0}$ と呼ぶ基数であり、これは $M$ の $2^{\aleph_0}$ です。

$M$ で CH が true の場合、$M$ と $M[c]$ の $2^{\aleph_0} = \aleph_1$、および $\aleph_1$ は両方で同じ基数になります。セット $2^\omega \cap M$ は、$M$ の全単射により、$M[c]$ のサイズ $\aleph_1 = 2^{\aleph_0}$ を持ちます。 @prop:cnch-ground-nullによるメジャーゼロがあります。したがって、古い実数はすべての実数と同じ数であり、メジャー ゼロのセットです。
:::

::: hint exr:cnch-stationary
$\alpha$ を $\alpha$ より上の $C$ の最小要素に送信する関数を近似します。
:::

::: solution exr:cnch-stationary
@thm:cnch-ccc-cardinals により、$\omega_1$ は $M$ と $M[G]$ で同じ順序数になります。

1. $M[G]$ では、$\alpha < \omega_1$ の場合、$f(\alpha)$ を $\alpha$ より上の $C$ の最小要素とします。 @lem:cnch-approximation により、$f(\alpha) \in F(\alpha) \subseteq \omega_1$ と $F(\alpha)$ が $M$ で数えられるような $F \in M$ が存在します。私たちは$M$で働いています。 $\omega_1$ の可算サブセットは制限されているため、$F(\alpha)$ のすべての要素の上に $h(\alpha) < \omega_1$ があります。させて
$$ D = \{\delta < \omega_1 : \delta > 0 \text{ is a limit ordinal, and } h(\alpha) < \delta \text{ for each } \alpha < \delta\} . $$
$\omega_1$ より小さい $D$ の要素の上限は $D$ にあります。ということで$D$は閉店です。 $D$ が無制限であることを確認するには、$\delta_0 < \omega_1$ とします。 $h(\alpha)$ と $\alpha \le \delta_n$ よりも $\delta_{n + 1} > \delta_n$ を選択してください。これらは数えられるほど多くの順序数であるため、これは可能です。続いて$\sup_n \delta_n \in D$。つまり、$D$ は $M$ のクラブです。 $\omega_1$ で閉鎖され制限されていないのは、$D$ および $\omega_1$ の $\Delta_0$ プロパティであるため、これは $M[G]$ のクラブでもあります。

$\delta \in D$ にしましょう。 $\alpha < \delta$ には、$\alpha < f(\alpha) < h(\alpha) < \delta$ と $f(\alpha) \in C$ があります。したがって、$C$ は $\delta$ では無制限であり、$C$ は閉じているため、$\delta \in C$ では制限されません。したがって、$D \subseteq C$。
2. $C \in M[G]$ を $\omega_1$ のクラブとします。パート 1 の $D$ を取り上げます。$S$ は $M$ 内で静止しているため、セット $S \cap D$ は空ではありません。したがって、$S \cap C$ は空ではありません。
:::

::: hint exr:cnch-diamond
セット $A \subseteq \omega_1$ とクラブ $C$ の名前を指定して、$q = \bigcup_n p_n$ が $A \cap \delta$ を認識し、$\delta \in C$ を強制法するように $p_0 \ge p_1 \ge \dots$ を構築します。ここで、$\delta$ は $\operatorname{dom}(q) \subseteq \delta$ の極限順序です。 $q$ にまだ何を追加できますか?
:::

::: solution exr:cnch-diamond
@thm:cnch-force-ch のパート 1 により、$\omega_1$ は $M$ と $M[G]$ で同じです。シーケンス $(A_\alpha)$ は $g$ から定義されているため、$M[G]$ および $A_\alpha \subseteq \alpha$ にあります。 $A \subseteq \omega_1$ と $C$ を $\omega_1$ のクラブとし、両方とも $M[G]$ にあります。 $\delta \in C$ と $A \cap \delta = A_\delta$ を探します。

$\dot{A}$ と $\dot{C}$ を 2 つのセットの名前とし、$p \in G$ で $\dot{A} \subseteq \check{\omega}_1$ と $\dot{C}$ が $\check{\omega}_1$ 内のクラブであることを強制法します。 $r \le p$にしましょう。 $r$ 以下の条件を構築します。

*2 つの小さなステップ* 私たちは $M$ で働いています。 $q \le p$ と $\beta < \omega_1$ とします。

- $q' \Vdash \dot{A} \cap \check{\beta} = \check{a}$には$q' \le q$と$a \in M$があります。 $H$ を $q \in H$ と総称します。集合 $\dot{A}_H \cap \beta$ は、可算順序数のサブセットです。したがって、$M$ の全単射は、それを $\omega$ から、または自然数から $2$ までの関数に変換し、定理のパート 1 により、$M$ になります。したがって、ある条件 $q' \in H$ は、ある $a \in M$ に対して $\dot{A} \cap \check{\beta} = \check{a}$ を強制法し、それを $q$ 以下にすることができます。
- $q' \le q$ と $\gamma$ には $\beta < \gamma < \omega_1$ と $q' \Vdash \check{\gamma} \in \dot{C}$ があります。 $p$ は $\dot{C}$ が無制限であることを強制法するため、これは当てはまります。

*シーケンス。* $p_0 = r$ とし、$\delta_0 < \omega_1$ を $\operatorname{dom}(r) \subseteq \delta_0$ とする。 $p_n$ と $\delta_n$ が指定された場合は、2 つの手順を使用します。 $p_{n + 1} \le p_n$、集合 $a_n$、順序数 $\gamma_n > \delta_n$ を取得します。
$$ p_{n + 1} \Vdash \dot{A} \cap \check{\delta}_n = \check{a}_n \wedge \check{\gamma}_n \in \dot{C} . $$
$\delta_{n + 1} < \omega_1$ を $\gamma_n$ および $\operatorname{dom}(p_{n + 1})$ のすべての要素より大きくします。 $M$ を選択すると、シーケンス全体が $M$ になります。

$q = \bigcup_n p_n$、$\delta = \sup_n \delta_n = \sup_n \gamma_n$、$a = \bigcup_n a_n$ とします。 @lem:cnch-union-condition、$q$ はすべての $p_n$ を下回る条件です。 $\dot{A} \cap \check{\delta} = \check{a}$を強制法します。 $\check{\delta}$ では $\dot{C}$ が無制限になるため、$q \Vdash \check{\delta} \in \dot{C}$ になります。そして、$\operatorname{dom}(q) \subseteq \delta$なので、$q$は、$\delta + \xi$と$\xi < \delta$の場所では何も決定しません。そこに $a$ と書きます。
$$ q^* = q \cup \{(\delta + \xi, 1) : \xi \in a\} \cup \{(\delta + \xi, 0) : \xi \in \delta \setminus a\} . $$
$\delta$ は可算であるため、これは条件です。 $q^* \in G$ の場合は、$A_\delta = a = A \cap \delta$ と $\delta \in C$。

各 $r \le p$ の下に、そのような $q^*$ があることを示しました。したがって、これらの条件のセットは $p$ よりも下に密集しています。 @thm:fnam-definabilityでは$M$にあり、@prop:fpos-dense-belowでは$G$に該当します。つまり、$\{\alpha < \omega_1 : A \cap \alpha = A_\alpha\}$は$M[G]$の各クラブ$C$と出会い、そこで静止します。これは、$M[G]$ 内の各 $A \subseteq \omega_1$ に当てはまります。したがって、$(A_\alpha)$ はダイヤモンド シーケンスです。
:::

::: solution exr:cnch-no-list
1. $E \subseteq \omega$ を有限とします。別の $n, n' \notin E$ を取得し、$\pi$ に交換させます。続いて$\pi \in \operatorname{fix}(E)$。名前 $\pi \dot{\ell}$ にはエントリ $(\operatorname{op}(\check{n}, \dot{a}_{n'}), \mathbb{1})$ があります。名前 $\dot{\ell}$ には、最初の部分が $\check{n}$ であるエントリが 1 つだけあり、これは $(\operatorname{op}(\check{n}, \dot{a}_n), \mathbb{1})$ です。したがって、$\pi \dot{\ell} \ne \dot{\ell}$、$E$ はサポート対象外です。

これは、リストの *1 つの名前* が $\mathrm{HS}$ にないことを示しています。リストには他にも多くの名前があり、そのうちの 1 つは対称的な名前である可能性があります。 @thm:cnch-no-choice の証明では、それらすべてが一度に除外されます。
2. $A \in N$ by @lem:cnch-hs。 $f: \omega \to A$ が $N$ 内にあり、範囲が無限であるとします。 $N$ では、$h(k)$ を、$f(m) \notin \{h(0), \dots, h(k - 1)\}$ を持つ最小の $m$ の値 $f(m)$ になるように定義します。次に、$h$ は $\omega$ から $A$ への 1 対 1 関数であり、$N$ は ZF のモデルであるため、$N$ に含まれます。これは @thm:cnch-no-choice と矛盾します。
3. このようなシーケンスが $N$ にあるとします。 $\omega$ の 2 つの異なるサブセット $a, b$ を比較できます。異なる最小の数が $b$ に属する場合は、$a < b$ とします。これは、選択の余地なく定義された $\mathcal{P}(\omega)$ の線形順序です。したがって、$N$ は、有限集合 $F_0$ の要素を昇順で書き込み、次に $F_1$ の要素を書き込みます。結果は、$\omega$ のサブセットから $A$ への関数です。 $A$ は無限であるため、$A$ で無限の範囲を持つ関数を $\omega$ から取得します。これはパート 2 と矛盾します。
:::

::: hint exr:cnch-continuity
$a \subseteq \omega$ を番号 $\sum_{n \in a} 2 \cdot 3^{-n-1}$ に送信します。 $A$ のイメージは、1 対 1 シーケンスを持たない実数の無限の有界セットです。
:::

::: solution exr:cnch-continuity
私たちは$N$で働いています。 $a \subseteq \omega$ の場合は $r(a) = \sum_{n \in a} 2 \cdot 3^{-n-1}$ にします。これが $[0, 1]$ のポイントであり、関数 $r$ は 1 対 1 です。$n$ が $a$ と $a'$ が異なる最小の数である場合、$r(a)$ と $r(a')$ は少なくとも $2 \cdot 3^{-n-1} - \sum_{k > n} 2 \cdot 3^{-k-1} = 3^{-n-1}$ 異なります。したがって、$B = r[A]$ は $[0, 1]$ の無限のサブセットであり、$\omega$ から $B$ への 1 対 1 関数はありません。

*蓄積ポイント* $J_0 = [0, 1]$ にしましょう。 $J_n$ が $B$ の点が無限にある閉区間の場合、それを 2 つの半分に切ります。少なくとも半分には、無限に多くの $B$ の点が含まれます。 $J_{n + 1}$ がある場合は左半分、そうでない場合は右半分とします。これには選択の余地がありません。 $b$ をすべての $J_n$ の共通点とします。次に、$b$ の周囲の各開いた間隔には、いくつかの $J_n$ が含まれるため、無限に多くの $B$ の点が含まれます。

*機能* $B' = B \setminus \{b\}$とします。 $x \in B'$ を $f(x) = 1$ とし、他のすべての $x$ を $f(x) = 0$ とします。次に、$f(b) = 0$、そして $b$ の各近隣には、$f(x) = 1$ を持つ $x$ があります。したがって、$f$ は $b$ で連続していません。

*シーケンス* $x_n \to b$ とします。無限に多くの $n$ に対して $x_n \in B'$ があるとします。これらの $x_n$ は、制限 $b \notin B'$ を持つ $B'$ のシーケンスを形成します。有限の数の値しか持たない場合、1 つの値が無限に頻繁に出現し、この値が限界となります。したがって、無限に多くの値があります。繰り返しがなければ、$\omega$ から $B$ への 1 対 1 の関数となり、存在しません。したがって、ほぼすべての $n$ および $f(x_n) \to 0 = f(b)$ は $x_n \notin B'$ になります。

*選択の使用* 通常の証明は $b$ で連続でない関数を取ります。したがって、一部の $\varepsilon > 0$ と各 $n$ について、$x$ と $|x - b| < 1 / (n + 1)$ および $|f(x) - f(b)| \ge \varepsilon$ の点のセットは空ではありません。次に、これらの各セットから $x_n$ を 1 つ「選択」します。これは実数のセットに対する可算選択です。 $N$ では、関数が失敗したことが示されています。
:::

::: hint exr:cnch-one-real
$x$ の素敵な名前は何行使用しますか?
:::

::: solution exr:cnch-one-real
$\mathbb{P} = \operatorname{Fn}(\kappa \times \omega, 2)$ とし、$\nu = \bigcup_n \{\check{n}\} \times C_n$ を $\nu_G = x$ (@prop:fnam-nice-names) という素敵な名前にします。 $M$で活動しています。各 $C_n$ はアンチチェーンであるため、数えることができます。それぞれの条件は有限です。したがって、$\bigcup_n C_n$ の条件では可算的に多くの行のみが発生します。 $S \subseteq \kappa$ を、これらすべての行を含む $M$ の可算無限集合とします。

*$S$の$G$の部分。* $\mathbb{P}_S = \operatorname{Fn}(S \times \omega, 2)$と$G_S = G \cap \mathbb{P}_S$としましょう。 2 つのメンバーの結合は有限であり、$\bigcup G$ に含まれるため、これは $\mathbb{P}_S$ のフィルターです。これは $M$ よりも一般的です。$D \in M$ を $\mathbb{P}_S$ 内で密にし、$D'$ を $S \times \omega$ の一部が $D$ 内にある $p \in \mathbb{P}$ のセットとします。次に$D' \in M$。 $p \in \mathbb{P}$ の場合は、$S \times \omega$ の $p$ の部分の下の $q \in D$ を取得します。次に、$p \cup q$ は関数であり、$D'$ にあります。したがって、$D'$ は密であり、$p \in G \cap D'$ があります。 $S \times \omega$ の部分は $p$ より弱いため、$G$ にあり、$G_S \cap D$ にあります。

*本物。* $C_n \cap G \ne \emptyset$ の場合に限り、$n \in x$ があり、これは $C_n \subseteq \mathbb{P}_S$ 以降、$C_n \cap G_S \ne \emptyset$ と同等です。ということで$x \in M[G_S]$。

*One Cohen real.* $e: \omega \to S \times \omega$ を $M$ の全単射とする。 $M$ の $\operatorname{Fn}(\omega, 2)$ と $\mathbb{P}_S$ の間の同型が得られます。したがって、$c = (\bigcup G_S) \circ e$ は、$M$ および $M[c] = M[G_S]$ に対するコーエン実数です。したがって、$x \in M[c]$。
:::

::: solution exr:cnch-aleph-omega-one
1. 私たちは$M$で働いています。 $f: \omega \to \kappa$にしましょう。各 $n$ について、$f(n) < \omega_{\alpha_n}$ を使用して最小の $\alpha_n < \omega_1$ を取得します。可算多くの可算順序数の上限は可算です。つまり、それは $\alpha < \omega_1$ の一部であり、$f$ は $\omega$ から $\omega_\alpha$ までの関数です。したがって、$\omega$ から $\kappa$ までの各関数は、すべての関数 $\omega \to \omega_\alpha$ と $\alpha < \omega_1$ の $\aleph_1$ セットの 1 つに含まれます。 GCH によれば、これらの各セットには最大で $\aleph_\alpha^{\aleph_\alpha} = 2^{\aleph_\alpha} = \aleph_{\alpha + 1} < \kappa$ 要素が含まれます。結合結合 (@thm:crd-union-bound)、$\kappa^{\aleph_0} \le \aleph_1 \cdot \kappa = \kappa$ によって。
2. @thm:cnch-continuum、$M[G]$ の $2^{\aleph_0} = \kappa$、$M$ 上の $\operatorname{Fn}(\kappa \times \omega, 2)$ 上の $G$ ジェネリック用。基数と $\omega_1$ は両モデルで同じなので、$M[G]$ では $\kappa = \omega_{\omega_1}$ になります。ここで、@cor:cnch-values の証明のように、モデルから一貫性へ進みます。@thm:gchl-consistency により、GCH を使用した ZFC は一貫性があり、この基本理論には @thm:fnam-consistency の形式を使用します。基数 $\aleph_{\omega_1}$ は、その共ファイナリティが $\omega_1$ であるため、特異です。
3. *少なくとも。* $M[G]$ には $2^{\aleph_1} \ge 2^{\aleph_0} = \aleph_{\omega_1}$ があります。 @cor:cof-cof-power、$\operatorname{cf} 2^{\aleph_1} > \aleph_1$、$\operatorname{cf} \aleph_{\omega_1} = \omega_1$ による。つまり、$2^{\aleph_1} \ne \aleph_{\omega_1}$、および$2^{\aleph_1} \ge \aleph_{\omega_1 + 1}$です。

*最大でも* $M$ 内の $\omega_1$ のサブセットの素敵な名前をカウントします。アンチチェーンは最大でも $\kappa^{\aleph_0} = \kappa$ 個あり、したがって、素敵な名前は最大でも $\kappa^{\aleph_1} \le \kappa^\kappa = 2^\kappa$ 個です。 GCH では、これは $\kappa^+ = \aleph_{\omega_1 + 1}$ です。
:::

::: hint exr:cnch-linear-order
パート 2 では、$p$ で 2 つの名前が等しいことを強制法し、$E_1 \cup E_2$ の行のみを使用します。 $\pi, \pi' \in \operatorname{fix}(E_1 \cap E_2)$ と $\pi(p), \pi'(p) \in G$ があるとします。 $\pi \sigma_1$ と $\pi' \sigma_1$ が同じ値であることを示します。$E_2 \setminus E_1$ を新しい行に移動します。パート 3 では、ペア $(\sigma, t)$ の軌道に番号を付けます。ここで、$t$ は、範囲が $\sigma$ をサポートする有限の数列です。
:::

::: solution exr:cnch-linear-order
1. $p \restriction E$ が $\varphi(\bar{\tau})$ を強制法しないとします。次に、$\neg \varphi$ の @lem:cnch-truth-n のパート 1 による、$q \Vdash_N \neg \varphi(\bar{\tau})$ を含む $q \le p \restriction E$ があります。 $F$ を、$p$ 内で発生する $E$ の外側の行の有限集合とします。 $q$ の行が空である、$E \cup F$ の外側の番号をできるだけ多く選択します。 $\pi \in \operatorname{fix}(E)$ をこれらの番号のセットで $F$ と交換しましょう。補題のパート 3 によると、$\pi(p) \Vdash_N \varphi(\bar{\tau})$。条件 $\pi(p)$ と $q$ は互換性があります。$E$ の行では、条件 $\pi(p)$ は $p \restriction E \subseteq q$ であり、その他の行では $q$ は空です。共通の拡張機能では $\varphi(\bar{\tau})$ と $\neg \varphi(\bar{\tau})$ が強制法されますが、これは不可能です。
2. $\sigma_1, \sigma_2 \in \mathrm{HS}$ に $E_1$ および $E_2$ をサポートさせ、両方の値を $x$ にします。 $E = E_1 \cap E_2$、$F_1 = E_1 \setminus E$、$F_2 = E_2 \setminus E$とします。一部の $p \in G$ は $\sigma_1 = \sigma_2$ を強制法します。パート 1 では、$p$ には $E_1 \cup E_2$ の行のみが発生すると想定できます。

*クレーム* $\pi, \pi' \in \operatorname{fix}(E)$ と $\pi(p), \pi'(p) \in G$ の場合は、$(\pi \sigma_1)_G = (\pi' \sigma_1)_G$。それを証明するために、各 $n \in F_2$ について、$p$ の行 $n$ が $g$ の行 $h(n)$ の一部となるような、$F_2$ から $\omega \setminus (E \cup \pi[F_1] \cup \pi'[F_1])$ への単射関数 $h$ を探します。指定された有限セットの外側のいくつかの行にこのパターンを持つ条件が密であるため、このような $h$ が存在します。 $\rho \in \mathcal{G}$ を $E$ 上の ID とし、$F_1$ 上の $\pi$ および $F_2$ 上の $h$ と同等とします。 $\eta \in \mathcal{G}$ を $E$ 上の ID とし、$F_1$ 上の $\pi'$ および $F_2$ 上の $h$ と同等とします。有限集合の単射関数は $\mathcal{G}$ の要素まで拡張されるため、$\rho$ と $\eta$ が存在します。ここで、$\rho(p) \in G$: $E$ および $\pi[F_1]$ の行では、$\pi(p)$ に等しく、行 $h(n)$ はこのように選択されました。同じく$\eta(p) \in G$。

@lem:cnch-truth-n、$\rho(p) \Vdash_N \rho \sigma_1 = \rho \sigma_2$、$\eta(p) \Vdash_N \eta \sigma_1 = \eta \sigma_2$ のパート 3 による。順列 $\pi$ と $\rho$ は $E_1$ に一致します。つまり、$\rho^{-1} \pi \in \operatorname{fix}(E_1)$、および$\pi \sigma_1 = \rho \sigma_1$です。同様に、$\rho$ と $\eta$ は $E_2$ に同意するため、$\pi' \sigma_1 = \eta \sigma_1$ と $\rho \sigma_2 = \eta \sigma_2$ になります。一緒に
$$ (\pi \sigma_1)_G = (\rho \sigma_1)_G = (\rho \sigma_2)_G = (\eta \sigma_2)_G = (\eta \sigma_1)_G = (\pi' \sigma_1)_G . $$
これは主張を証明します。 $\pi'$ の ID を使用すると、$\pi(p) \in G$ を持つ各 $\pi \in \operatorname{fix}(E)$ の $(\pi \sigma_1)_G = x$ がわかります。

*名前。* $\mu$ を、$\pi \in \operatorname{fix}(E)$ および $t \in \mathbb{P}$ と $(\theta, t) \in \pi \sigma_1$、$r \le t$、および $r \le \pi(p)$ が存在するすべてのペア $(\theta, r)$ のセットとします。これは $M$ の名前であり、そのドメインは $\mathrm{HS}$ に含まれます。 $\rho \in \operatorname{fix}(E)$ の場合、$\pi$ では $\rho \pi$ も $\operatorname{fix}(E)$ に含まれるため、$\rho \mu = \mu$ になります。したがって、$E$ は $\mu$ および $\mu \in \mathrm{HS}$ のサポートです。値 $\mu_G$ は、$\pi \in \operatorname{fix}(E)$ と $\pi(p) \in G$ のセット $(\pi \sigma_1)_G$ の和集合です。それらはすべて$x$であり、$\pi$がアイデンティティになる可能性があります。つまり$\mu_G = x$。

*最小のサポート。* $e(x)$ を、可能な限り最小の要素数を持つ $x$ の名前のサポートとします。 $E'$ が $x$ の名前をサポートする場合、$e(x) \cap E'$ もサポートします。このセットの要素は $e(x)$ よりも少なくありません。つまり$e(x) \subseteq E'$。
3. $X = \tau_G$を$\tau \in \mathrm{HS}$にしましょう。 $M$ での置換により、このプロパティを持つ $\mathrm{HS}$ の名前のセット $S_0 \in M$ が存在します。 $\sigma \in \operatorname{dom}(\tau)$ と $p \in \mathbb{P}$ を仮定し、$E \subseteq \omega$ を有限とします。 $E$ をサポートする一部の $\mu \in \mathrm{HS}$ が $p \Vdash_N \sigma = \mu$ の場合、これは $E$ をサポートする一部の $\mu \in S_0$ に当てはまります。 $S = \{\pi \mu : \pi \in \mathcal{G},\ \mu \in S_0\}$にしましょう。次に、各 $x \in X$ には、@lem:cnch-truth-n のパート 1 によって、$x$ という名前の各サポート $E$ と、サポート $E$ を持つ $S$ の名前があります。

$Q \in M$ を $(\sigma, t)$ のペアのセットとし、$\sigma \in S$ と $t$ が、範囲が $\sigma$ のサポートである異なる数値の有限シーケンスとなるようにします。グループ $\mathcal{G}$ は、$\pi(\sigma, t) = (\pi \sigma, \pi \circ t)$ による $Q$、@lem:cnch-hs のパート 1 に基づいて活動します。 $M$ では、$\alpha$ の下に順序数 $\xi$ によって軌道に番号を付けます。 $O_\xi$ を $\xi$ という番号の軌道とします。

*軌道は $t$ の関数です。* $(\sigma, t)$ と $(\sigma', t)$ が同じ軌道上にあるとします。次に、$\sigma' = \pi \sigma$ と $\pi \circ t = t$、一部の $\pi$。したがって、$\pi$ は、$\sigma$ および $\sigma' = \sigma$ のサポートである $t$ の範囲を修正します。

長さ $k$ の $t$ の場合、$a_t = (a_{t(0)}, \dots, a_{t(k - 1)})$ とし、$\dot{a}_t = \{(\operatorname{op}(\check{\imath}, \dot{a}_{t(i)}), \mathbb{1}) : i < k\}$ とします。 $\mathrm{HS}$、$\pi \dot{a}_t = \dot{a}_{\pi \circ t}$の$a_t$の名前です。しましょう
$$ \dot{K} = \{(\operatorname{op}(\operatorname{op}(\dot{a}_t, \check{\xi}), \sigma), \mathbb{1}) : \xi < \alpha,\ (\sigma, t) \in O_\xi\} . $$
各 $\pi \in \mathcal{G}$ は、各軌道をそれ自体にマッピングするため、$\dot{K}$ をそれ自体にマッピングします。つまり、$\dot{K} \in \mathrm{HS}$。 $K = \dot{K}_G \in N$にしましょう。次に、$(\sigma, t) \in O_\xi$の$K(a_t, \xi) = \sigma_G$。これは関数です。行はペアごとに異なるため、$a_t$ は $t$ を決定し、$t$ と $\xi$ は $\sigma$ を決定します。 $E$ が $x \in X$ という名前のサポートである場合、このサポートと値 $x$ を持つ $\sigma \in S$ を取得し、$t$ を $E$ のリストとします。ペア $(\sigma, t)$ は、どこかの軌道 $O_\xi$ および $K(a_t, \xi) = x$ 上にあります。
4. 私たちは$N$で働いています。 $x \in X$ の場合は、$(s, \xi)$ と $K(s, \xi) = x$ のペアを検討してください。 $s$ の条件セットは、$x$ という名前のサポート $E$ に対して $\{a_n : n \in E\}$ です。パート 2 までに、これらの有限セットの中に少なくとも 1 つ、つまり $u(x) = \{a_n : n \in e(x)\}$ が存在し、パート 3 までにそれが発生します。 $\xi(x)$ を、$u(x)$ または $s$ のリストの $K(s, \xi) = x$ となるような最小の $\xi$ とします。集合 $u(x)$ には、繰り返しのない有限個のリストしかありません。セット $A$ は、@exr:cnch-no-list の解からの線形次数を持ちます。したがって、有限集合 $u(x)$ のリストには辞書編集的な順序があります。 $s(x)$ を $s$ と $K(s, \xi(x)) = x$ の最初のリストとします。

関数 $x \mapsto (s(x), \xi(x))$ は、$K$ および $X$ から $N$ に定義されているため、$N$ にあります。 $x = K(s(x), \xi(x))$ 以降は 1 対 1 です。

セット $A^{< \omega} \times \alpha$ には線形順序があり、最初に順序数を比較し、次にシーケンスの長さを比較し、次にシーケンスが異なる最初の項ごとに比較します。したがって、$X$ は $N$ に線形順序を持ちます。
5. 線形秩序は適切な秩序よりも劣ります。集合 $A$ は実数の集合として線形順序を持ち、$N$ には整順序がありません。使用した要素は有限集合と順序数集合で取得されるため、最小限の要素が存在します。 $A$ の空ではない任意のサブセットの要素を選択する場合、線形順序では規則が与えられません。
:::

::: solution exr:cnch-largest
1. 関数 `Largest` はこれらのサイズを与えます。

|ポイント | 3 | 4 | 5 | 6 | 7 |
   |---|---:|---:|---:|---:|---:|
|ペア | 3 | 4 | 5 | 6 | 6 |
|トリプル | | 4 | 6 | 10 | |

$3$ および $6$ 点の場合、ペアの最大のファミリーは 1 つの三角形と 2 つの三角形です。 @sec:cnch-delta-system の開始までに、どのような数のポイントでも $6$ を超えるペアを作成することはできません。
2. ポイントが少ないファミリーでは、選択できるセットが少なくなります。 $20$ トリプルには、異なるポイントに 2 つのコピーが必要です。$6$ ポイントのみでは、2 番目のコピーのためのスペースがありません。 $6$ ポイントの値 $10$ は、@eq:cnch-ten の 10 個のトリプルによって達成されます。

チェックの場合、`Delta(Twenty(), 3)` の答えは「なし」です。ポイントのトリプルは $\binom{12}{3} = 220$ ありますが、そのうちの $200$ はファミリーにありません。これらのそれぞれについて、`Delta` は新しいトリプルを持つファミリーの 3 人のメンバーを見つけます。これは手で見ることもできます。新しいトリプルには 2 つのコピーに 3 つのポイントがあるため、そのうちの 2 つは同じコピーにあります。コピー内の点の各ペアは、正確に 2 つのメンバー内にあります。この 2 人のメンバーと新しいトリプルは Δ システムを形成し、そのルートはペアです。

したがって、トリプルを追加することはできません。これは、$20$ が最大の数であることを示しているわけではありません。拡張できないファミリは最大の数である必要はありません。限界はアボットとガードナーの定理です。
:::

::: solution exr:cnch-lean
```lean
import Mathlib.Data.Finset.Card

example (F : Finset (Finset ℕ)) (h2 : ∀ A ∈ F, A.card = 2) (h7 : 7 ≤ F.card) :
    ∃ A ∈ F, ∃ B ∈ F, ∃ C ∈ F, A ≠ B ∧ A ≠ C ∧ B ≠ C ∧
      A ∩ B = A ∩ C ∧ A ∩ B = B ∩ C := by
  by_cases h : ∃ x, 2 < (F.filter (x ∈ ·)).card
  · -- three pairs with a common point
    obtain ⟨x, hx⟩ := h
    have key : ∀ A ∈ F, ∀ B ∈ F, x ∈ A → x ∈ B → A ≠ B → A ∩ B = {x} := by
      intro A hA B hB hxA hxB hne
      refine (Finset.eq_of_subset_of_card_le (by simp [hxA, hxB]) ?_).symm
      by_contra hc
      rw [Finset.card_singleton, not_le] at hc
      have hAB := Finset.eq_of_subset_of_card_le
        (Finset.inter_subset_left (s₁ := A) (s₂ := B)) (by rw [h2 A hA]; omega)
      have hBA := Finset.eq_of_subset_of_card_le
        (Finset.inter_subset_right (s₁ := A) (s₂ := B)) (by rw [h2 B hB]; omega)
      exact hne (hAB.symm.trans hBA)
    obtain ⟨A, B, C, hA, hB, hC, hAB, hAC, hBC⟩ := Finset.two_lt_card_iff.mp hx
    rw [Finset.mem_filter] at hA hB hC
    have e1 := key A hA.1 B hB.1 hA.2 hB.2 hAB
    have e2 := key A hA.1 C hC.1 hA.2 hC.2 hAC
    have e3 := key B hB.1 C hC.1 hB.2 hC.2 hBC
    exact ⟨A, hA.1, B, hB.1, C, hC.1, hAB, hAC, hBC, e1.trans e2.symm, e1.trans e3.symm⟩
  · -- each pair meets at most three pairs, with itself
    simp only [not_exists, not_lt] at h
    have meet : ∀ A ∈ F, (F.filter (fun B => ¬ Disjoint A B)).card ≤ 3 := by
      intro A hA
      obtain ⟨a, b, -, hab⟩ := Finset.card_eq_two.mp (h2 A hA)
      have ha : a ∈ A := by simp [hab]
      have hb : b ∈ A := by simp [hab]
      have hsub : F.filter (fun B => ¬ Disjoint A B) ⊆
          F.filter (a ∈ ·) ∪ F.filter (b ∈ ·) := by
        intro B hB
        simp only [hab, Finset.mem_filter, Finset.mem_union, Finset.disjoint_insert_left,
          Finset.disjoint_singleton_left] at hB ⊢
        tauto
      have hboth : 0 < (F.filter (a ∈ ·) ∩ F.filter (b ∈ ·)).card :=
        Finset.card_pos.mpr ⟨A, by simp [hA, ha, hb]⟩
      have := Finset.card_le_card hsub
      have := Finset.card_union_add_card_inter (F.filter (a ∈ ·)) (F.filter (b ∈ ·))
      have := h a
      have := h b
      omega
    have ne : ∀ A ∈ F, ∀ B, Disjoint A B → A ≠ B := by
      rintro A hA B hAB rfl
      have := h2 A hA
      simp_all
    obtain ⟨A, hA⟩ := Finset.card_pos.mp (show 0 < F.card by omega)
    obtain ⟨B, hB, hB'⟩ := Finset.exists_mem_notMem_of_card_lt_card
      ((meet A hA).trans_lt (show 3 < F.card by omega))
    have hAB : Disjoint A B := by simpa [hB] using hB'
    obtain ⟨C, hC, hC'⟩ := Finset.exists_mem_notMem_of_card_lt_card
      (((Finset.card_union_le _ _).trans (Nat.add_le_add (meet A hA) (meet B hB))).trans_lt
        (show 3 + 3 < F.card by omega))
    have hABC : Disjoint A C ∧ Disjoint B C := by simpa [hC] using hC'
    refine ⟨A, hA, B, hB, C, hC, ne A hA B hAB, ne A hA C hABC.1, ne B hB C hABC.2, ?_, ?_⟩
    · rw [Finset.disjoint_iff_inter_eq_empty.mp hAB, Finset.disjoint_iff_inter_eq_empty.mp hABC.1]
    · rw [Finset.disjoint_iff_inter_eq_empty.mp hAB, Finset.disjoint_iff_inter_eq_empty.mp hABC.2]
```

証明には本文の 2 つの場合があります。ある点 $x$ が 3 つ以上のメンバーにある場合は、そのうちの 3 つを取得します。 `key` により、そのうちの 2 つは交差 $\{x\}$ を持ちます。2 つの要素がある場合、それは両方のセットと等しくなります。各ポイントが最大 2 つのメンバー内にある場合、`meet` は、`F` の最大 3 つのメンバーがメンバー `A` と出会い、その中に `A` 自体が含まれていることを示します。 $A = \{a, b\}$ の場合、これらのメンバーには $a$ または $b$ が含まれており、`A` は両方のリストにカウントされます。ということで$2 + 2 - 1 = 3$。 $3 < 7$ 以降、このリストの外に `B` があります。 $3 + 3 < 7$ 以降、`A` および `B` のリストの外に `C` があります。 3 つのセットはペアごとに素であり、すべての交差は空です。
:::
