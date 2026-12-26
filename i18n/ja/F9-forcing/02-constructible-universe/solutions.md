---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:cstr-opening
1. 「$x$ は推移的です」: $\neg \exists y\, \exists z\ (z \in y \wedge y \in x \wedge z \notin x)$。 $\{1\}$ の場合のみ false です。
2. 式によれば、$x$ には空のセットが含まれます。 $\{1, 2\}$ を選択します。
3. いいえ。$y \in z$ と $y, z \in A$ の式はすべて false です。 $0$ と $\{1\}$ を交換しても、真理値は変わりません。したがって、式は両方の要素に当てはまるか、どちらの要素にも当てはまりません。
:::

::: answer chk:cstr-definable
1. $\operatorname{Def}(\{\emptyset\}) = \{\emptyset, \{\emptyset\}\} = 2$、および$\operatorname{Def}(2) = \{0, 1, \{1\}, 2\} = V_3$。
2. $\forall u\ \bigl(u \in v \leftrightarrow \forall w\ (w \in u \leftrightarrow \forall z\ z \notin w)\bigr)$。 3 つの量化子があります。
3. はい。 $A$ の有限サブセットは、@prop:cstr-def-basic のパート 3 によって $\operatorname{Def}(A)$ に存在し、その補数はパート 2 によって存在します。
4. 最後に。分離するとそれぞれの単体セットが$D(A, \varphi, a)$となります。交換では、これらのセットを $(\varphi, a)$ のペアごとに 1 つずつ、1 つのセットにまとめます。
:::

::: answer chk:cstr-levels
1. $\omega + 1$ は $L_{\omega + 2}$ にはありますが、$L_{\omega + 1}$ にはありません。したがって、$\{\omega + 1\}$ は $L_{\omega + 2}$ のサブセットであり、$L_{\omega + 1}$ のサブセットではありません。 $L_{\omega + 3}$に登場。同様に、$\omega \in L_{\omega + 1}$ から $\{\omega\} \in L_{\omega + 2}$ が得られ、$\{\{\omega\}\}$ が $L_{\omega + 3}$ に表示されます。
2. @prop:cstr-levels のパート 4 による $|L_{\omega + 1}| = |\omega + 1| = \aleph_0$。すべての素数のセットは算術的なものであるため、$L_{\omega + 1}$ x @prop:cstr-arithmetical になります。
3. いいえ。$V_\omega$ の各サブセットは、その要素 $x$ のセット $\{x\}$ の和集合であり、これらは $\operatorname{Def}(V_\omega)$ にあります。
4. $\kappa$ から $\alpha$ への全単射、$\kappa \times \kappa$ から $\kappa$ への全単射、および $\omega$ からコードへのマップを修正します。有限数の空でない集合の場合、論理規則に従って、それぞれの要素を 1 つ選択できます。その後、各 $f_\beta$ がルールに従って以前のマップから計算されます。
:::

::: answer chk:cstr-zf
1. $\{a\}$ と $\{a, b\}$ は $L_\alpha$ の有限サブセットであるため、$L_{\alpha + 1}$ に含まれます。ペア $(a, b) = \{\{a\}, \{a, b\}\}$ は $L_{\alpha + 1}$ の有限サブセットであるため、$L_{\alpha + 2}$ 内にあります。
2. $\{x \in \mathcal{P}(A) : x \in \mathbf{L}\}$なので$\mathbf{V}$に分離して存在します。 $A$ の各サブセットが構築可能であれば、それは $\mathcal{P}(A)$ と正確に等しくなります。有限の $A$ の場合、これは当てはまります。無限の $A$ の場合、失敗する可能性があります。
3. $\beta_1$ へのステップでは、$L_{\beta_0}$ の要素が証明されます。しかし、$L_{\beta_1}$ には新しい要素があり、その目撃者は $L_{\beta_1}$ の外にいる可能性があります。無限に多くのステップを経た後、結合の各要素はあるステップ $n$ に存在し、その証人はステップ $n + 1$ に来ました。
4. ペアリング、ユニオン、無限は真です。 $a, b \in L_{\omega + n}$ の場合、ペアは $L_{\omega + n + 1}$ にあり、$\bigcup a$ にもあります。置換は false です。「$y = \omega + n$」は、$\omega$ から $y$ までをカウントする有限関数を使用して $L_{\omega + \omega}$ で表現できます。 $L_{\omega + \omega}$ の各要素は $L_{\omega + n}$ のサブセットであるため、$n \in \omega$ の値は $L_{\omega + \omega}$ の 1 つのセットには含まれません。冪集合も false です。 @prop:cstr-levels のパート 4 のレシピは、各 $n \ge 1$ に対して、$\omega$ から $L_{\omega + n}$ へのマップ $f_n$ を提供します。 $L_{\omega + n}$ に関する真実は、@prop:cstr-arithmetical の $\mathrm{Tr}$ と同様に、数段階後に判明します。つまり$f_n \in L_{\omega + \omega}$。セット $d_n = \{k \in \omega : k \notin f_n(k)\}$ は $L_{\omega + \omega}$ にありますが、$L_{\omega + n}$ にはありません。したがって、$L_{\omega + \omega}$ の要素には、$L_{\omega + \omega}$ にある $\omega$ のすべてのサブセットが含まれません。
:::

::: answer chk:cstr-minimal
1. @thm:cstr-minimal により、$\mathbf{L}$ は $N_1$ および $N_2$ のサブセットになります。
2. $\mathbf{L}^M = L_\delta$。これは ZF のモデルです。@thm:cstr-zf の証明は ZF の公理から $\varphi^{\mathbf{L}}$ を導き出し、これらは $M$ にも当てはまります。したがって、$\varphi^{\mathbf{L}}$ は $M$ で true であり、これは、$\varphi$ が $L_\delta$ で true であることを示します。
3. $L_\alpha \in N$ を取得するには、$\alpha \in N$ が必要です。 $N$ に $\delta$ より下の順序数のみがある場合、$L_\delta \subseteq N$ のみが得られます。
4. $\mathbf{L}$ では、文は $\mathbf{L}$ 内で構築を行うときに得られる段階について語っています。これらが同じ段階であることを証明しなければなりません。 $\mathbf{HOD}$ の場合、この種の文は偽になる可能性があります (@exr:cstr-hod-hod)。
:::

::: answer chk:cstr-recognition
1. いいえ、両方ともです。推移集合 $M$ で $\sigma$ が true の場合、$M \cap \mathbf{Ord}$ は極限順順序数です。こちらは$\omega + 1$と$\omega_1 + 1$です。
2. $\delta$ は極限順序数であり、$L_\delta \subseteq M$ です。一部の$x \in M$は$\alpha \in M$の$L_\alpha$にはないので、$L_\delta \ne M$になります。
3. @lem:cstr-reflection では、可算多数の順序数 $\beta_n < \kappa$ の上限が $\kappa$ より小さい必要があります。 $\kappa = \omega$ の場合、これは false です。無限の公理にも $\kappa > \omega$ が必要です。
4. おそらく累乗集合公理を除く ZF のすべての公理は、$L_\kappa$ で真です。 $\kappa = \omega_1$ および $\mathbf{V} = \mathbf{L}$ の場合、そこでの電力設定公理は false になります (@ex:cstr-omega-one)。
:::

::: answer chk:cstr-relative
1. どちらも$\mathbf{L}$です。 $\omega$ と $\{\omega, 5\}$ のセットは $\mathbf{L}$ 内にあり、$\mathbf{L}$ は内部モデルです。つまり、$\mathbf{L}[\omega]$ と $\mathbf{L}(\{\omega, 5\})$ が含まれており、各内部モデルに含まれています。
2. $\mathbf{L}[x]$はインナーモデル、$y \cap \mathbf{L}[x] = y \in \mathbf{L}[x]$です。ここで、@thm:cstr-l-of-a のパート 1 を $A = y$ に使用します。
3. $z = \{2n : n \in x\} \cup \{2n + 1 : n \in y\}$。両方のセットは、$\mathbf{L}[z]$ の $z$ から計算できます。
4. $N$ を、$\omega$ のすべてのサブセットを含む内部モデルとする。次に、$N$ の $\omega$ の冪集合は $\mathbb{R}$、つまり $\mathbb{R} \in N$、$\mathbf{L}(\mathbb{R}) \subseteq N$ になります。逆に、$\mathbb{R}$ を含む各内部モデルにはその要素が含まれます。最小のものは$\mathbf{L}(\mathbb{R})$です。
:::

::: answer chk:cstr-hod
1. 素数の集合は、「$x$ がすべての素数の集合である」という集合 $x$ のみです。したがって、パラメータなしの @lem:cstr-od-meaning による $\mathrm{OD}$ になります。その要素は自然数なので、$\mathbf{HOD}$ になります。
2. $x = E(\xi)$ と $y = E(\eta)$ とします。この場合、$\{x, y\}$ は $z = \{E(\xi), E(\eta)\}$ を持つ唯一のセット $z$ であり、同じことがユニオンでも機能します。 $x$ の要素は $\mathrm{OD}$ にある必要はありません。 $\mathbb{R}$ のセットは $\mathrm{OD}$ にあり、実数には名前がない可能性があります。
3. 最大値は 2、2、1、2、1 です。したがって、順序は $(1, 1) < (0, 0, 1) < (2) < (0, 2) < (2, 0)$ になります。
4. これは、スキーマであるリフレクション原理を使用します。すべての式に対する 1 つの定理は、変数 $\varphi$ に対して「$\mathbf{V}$ では $\varphi$ が真である」と言わなければなりませんが、これを表現することはできません。
:::

::: answer chk:cstr-computing
1. 原子式によりセル $\{00, 11\}$ および $\{01, 10\}$ が得られます。0 と 1 は 2 つの要素を表します。各ペアから、1 つのエントリの変更が両方のセルに到達します。したがって、セルはカットされず、最後には 2 つのセルが残ります。 $00$ と $11$ のペアは 1 つのセル内にあるため、ブロックは 1 つあり、パラメータなしで定義できるのは $\emptyset$ と $A$ のみです。
2. 2 つ目は、等しい要素のペアと、異なる要素のペアです。
3. $k = 1$ の場合、原子式 $x = x$ と $x \in x$ は 2 つの要素を切り取らず、「$x$ がある」は唯一のセルに到達します。したがって、アルゴリズムは $\emptyset$ と $A$ のみを検出します。変数が 1 つだけでは十分ではありません。
4. $\{1\}$ の式の否定: $\neg (\exists y\ y \in x \wedge \exists y\ x \in y)$。
:::

## 演習

::: solution exr:cstr-one-element
どちらのセットにも要素が 1 つだけあります。つまり、$\exists y\, \forall z\ (z \in x \leftrightarrow z = y)$ はそのような式になります。セット $0$ には要素がありませんが、$2$ には 2 つの要素があります。
:::

::: solution exr:cstr-l-five
4つの要素を持つ$L_3 = V_3$があります。 $L_3$ は有限であるため、@prop:cstr-def-finite により、$L_4 = \mathcal{P}(L_3)$ には $2^4 = 16$ 要素があり、$L_5 = \mathcal{P}(L_4)$ には $2^{16} = 65536$ が含まれます。 $L_4 \subseteq L_5$として、$65536 - 16 = 65520$の新しいセットがあります。
:::

::: solution exr:cstr-omega-singleton
$\beta = \omega + 2$。 @prop:cstr-levels、$\omega \in L_{\omega + 1}$、$\omega \notin L_\omega$ のパート 2 による。したがって、$\{\omega\}$ は $L_{\omega + 1}$ の有限サブセットであり、$L_{\omega + 2}$ 内にあります。 $L_{\omega + 1}$ の要素は $L_\omega$ のサブセットであり、$\{\omega\}$ は 1 つではありません。
:::

::: solution exr:cstr-finite-subsets
最初のクレームは、$A = L_\alpha$ に対する @prop:cstr-def-basic のパート 3 です。パラメータとして要素を含む式 $x_0 = x_1 \vee \dots \vee x_0 = x_n$ がセットを定義します。極限 $\lambda$ の場合、$F \subseteq L_\lambda$ を有限とします。各要素は $\alpha < \lambda$ を持ついくつかの $L_\alpha$ にあります。 $\alpha$ をこれらの有限個の順序数の中で最大のものとします。次に、$F \subseteq L_\alpha$、つまり $F \in L_{\alpha + 1} \subseteq L_\lambda$ です。
:::

::: solution exr:cstr-stage-element
1. 式 $x_0 = x_0$ は、$L_\alpha$ よりも $L_\alpha$ を定義するため、$L_\alpha \in L_{\alpha + 1}$ になります。セット自体が要素であることはありません。 @prop:cstr-levels、$L_\alpha \subseteq V_\alpha$のパート3までなので、ランクはせいぜい$\alpha$です。 $\alpha \subseteq L_\alpha$ なので、ランクは少なくとも $\alpha$ です。
2. パラメータ $b$ を使用すると、式 $x_0 \ne x_1$ によってセットが定義されるため、セットは $L_{\alpha + 1}$ になります。ランクが依然として $\alpha$ であることがわかります。 $\alpha$ が制限である場合、$L_\alpha \setminus \{b\}$ の順序数は $\alpha$ では無制限になります。 $\alpha = \gamma + 1$ の場合、$\gamma$ と $L_\gamma$ は $L_\alpha$ にあり、両方ともランク $\gamma$ になります。 $\gamma$ は無限であり、$\{1\} \in L_\gamma$ は順序数ではないため、これらは異なります。そのうちの 1 つは $b$ ではありません。ということでランクは$\alpha$です。 $L_\alpha \subseteq V_\alpha$ のすべての要素は $\alpha$ よりもランクが低いため、セットは新しいです。 $b$ が異なれば、セットも異なります。したがって、少なくとも $|L_\alpha| = |\alpha|$ 個の新しいセットがあり、多くても $|L_{\alpha + 1}| = |\alpha|$ 個の新しいセットがあります。番号は$|\alpha|$です。
:::

::: solution exr:cstr-rank
1. $x$の構築順序を$\alpha$とする。次に、$x \subseteq L_\alpha \subseteq V_\alpha$ となるため、$x$ のランクは最大でも $\alpha$ になります。
2. @prop:cstr-arithmetical の集合 $\mathrm{Tr}$ は $\omega$ の無限サブセットであるため、そのランクは $\omega$ です。これは $L_{\omega + 2}$ にあり、$L_{\omega + 1}$ には含まれていないため、順序は $\omega + 1$ になります。
3. セット $L_{\gamma + 1}$ は可算です。 $\omega$ には数え切れないほど多くの無限のサブセットがあり、それぞれのランクは $\omega$ であり、$\mathbf{V} = \mathbf{L}$ までにそれらはすべて構築可能です。したがって、そのうちの 1 つは $L_{\gamma + 1}$ にはなく、その構築順序は $\gamma$ より大きくなります。
:::

::: solution exr:cstr-h-omega-one
$\mathbf{V} = \mathbf{L}$ として、選択公理は真 (@cor:cstr-v-equals-l) であり、$\omega_1$ は正規です。

*$L_{\omega_1} \subseteq H(\omega_1)$.* $x \in L_\alpha$ を可算無限の $\alpha$ とします。セット $L_\alpha$ は推移的かつ可算であり、$\operatorname{TC}(x) \subseteq L_\alpha$ です。したがって、$\operatorname{TC}(x)$ は可算です。

*$H(\omega_1) \subseteq L_{\omega_1}$.* $x \in H(\omega_1)$ とし、$T = \{x\} \cup \operatorname{TC}(x)$ とします。これは可算推移集合です。 $\mathbf{V} = \mathbf{L}$ と @prop:cstr-l-kappa のパート 1 により、$\sigma$ が $L_\delta$ で真となるような、$x \in L_\delta$ を伴う制限 $\delta$ があります。続いて$T \subseteq L_\delta$。 @thm:lsk-downward によって、$T \subseteq X$ および $(X, \in) \preccurlyeq (L_\delta, \in)$ を含む可算 $X$ が存在します。 $\pi$を$X$と$M$のイメージの崩壊とします。文 $\sigma$ は $X$ で真であるため、$M$ でも真であり、$M$ は推移的です。 @thm:cstr-recognition、極限順序数 $\gamma$ の場合は $M = L_\gamma$。 $M$ が可算であるため、$\gamma$ も可算です。セット $T$ は $X$ の推移的なサブセットであるため、$\pi$ はその要素 (@lem:absm-collapse) を移動しません。ということで$x = \pi(x) \in L_\gamma \subseteq L_{\omega_1}$。
:::

::: solution exr:cstr-l-of-a-cap
どちらの階層も $\emptyset$ で始まり、制限では両方とも共用体を取ります。 $X = L_\alpha[A] = L_\alpha[B]$にしましょう。 $X \subseteq \mathbf{L}[A]$として、$A \cap X = A \cap \mathbf{L}[A] \cap X = B \cap X$があります。したがって、構造 $(X, \in, A \cap X)$ と $(X, \in, B \cap X)$ は同じであり、$L_{\alpha + 1}[A] = \operatorname{Def}_A(X) = \operatorname{Def}_B(X) = L_{\alpha + 1}[B]$ です。

$A = \{x\}$を$x \notin \mathbf{L}$にしましょう。 $L_\alpha[A] = L_\alpha$を帰納法で示します。これが $\alpha$ に当てはまる場合、$x$ は $\mathbf{L}$ にないため、$A \cap L_\alpha = \emptyset$ になります。したがって、新しい関係記号はどこでも false となり、定義可能なセットは追加されません。これにより、$L_{\alpha + 1}[A] = L_{\alpha + 1}$ が得られます。つまり$\mathbf{L}[\{x\}] = \mathbf{L}$。セット $x$ はステージの要素ではないため、式はそれを認識することはありません。
:::

::: solution exr:cstr-l-singleton
$\mathbf{L}(\{x\})$ は $\{x\}$ を含む内部モデルであり、推移的です。つまり、$x$ と $x \cap \mathbf{L}(\{x\}) = x$ が含まれます。 @thm:cstr-l-of-a、$\mathbf{L}[x] \subseteq \mathbf{L}(\{x\})$のパート1による。逆に、$\mathbf{L}[x]$ は $x$ を含む内部モデルであるため、$\{x\}$ が含まれます。定理のパート 2、$\mathbf{L}(\{x\}) \subseteq \mathbf{L}[x]$ による。 2 つのクラスは同等であり、選択は $\mathbf{L}[x]$ で true であるため、$\mathbf{L}(\{x\})$ でも true になります。
:::

::: solution exr:cstr-v-l-hod
*第一証明* @thm:cstr-hod により、$\mathbf{HOD}$ は内側のモデルです。つまり、$\mathbf{V} = \mathbf{L} \subseteq \mathbf{HOD}$。

*2 番目の証明* $\alpha$ 上の帰納法により、$L_\alpha \subseteq \mathrm{OD}$ であることを示します。 $0$ と制限については、これは明らかです。 $x \in L_{\alpha + 1}$ とすると、コード $\varphi = d(n)$ と値 $a_1, \dots, a_k \in L_\alpha$ の割り当て $a$ の場合は $x = D(L_\alpha, \varphi, a)$ になります。一部の順序数 $\xi_i$ に対する帰納法 $a_i = E(\xi_i)$。したがって、$z$と$z = D(L_\alpha, d(n), (E(\xi_1), \dots, E(\xi_k)))$のセットは$x$のみとなります。これにより、順序数 $\alpha, n, \xi_1, \dots, \xi_k$ を使用して $x$ という名前が付けられるため、$x \in \mathrm{OD}$ by @lem:cstr-od-meaning になります。ということで$\mathbf{L} \subseteq \mathrm{OD}$。 $\mathbf{V} = \mathbf{L}$ の場合、推移閉包の各セットと各要素は $\mathrm{OD}$ および $\mathbf{HOD} = \mathbf{V}$ にあります。
:::

::: solution exr:cstr-v-omega
1. $V_\omega = L_\omega$ は @prop:cstr-levels のパート 3 です。 $V_{\omega + 1}$ には $\omega$ のすべてのサブセットが含まれるため、数えられませんが、$L_{\omega + 1}$ は数えられます。セット $\mathrm{Tr}$ は $V_{\omega + 1}$ にあり、$L_{\omega + 1}$ にはありません。
2. $\alpha > \omega$として、$\mathcal{P}(\omega) \subseteq V_{\omega + 1} \subseteq V_\alpha = L_\alpha$があります。つまり、$2^{\aleph_0} \le |L_\alpha| = |\alpha|$。
3. $\alpha_0 = \gamma + 1$ にしましょう。 $\mathbf{V} = \mathbf{L}$ により、集合 $V_{\alpha_n}$ の各要素はある段階にあり、置き換えることにより、$V_{\alpha_n} \subseteq L_{\alpha_{n + 1}}$ を持つ順序数 $\alpha_{n + 1} > \alpha_n$ が存在します。少なくとも 1 つを選択してください。 $\alpha = \sup_n \alpha_n$にしましょう。続いて$V_\alpha = \bigcup_n V_{\alpha_n} \subseteq \bigcup_n L_{\alpha_{n + 1}} = L_\alpha \subseteq V_\alpha$。
:::

::: solution exr:cstr-new-reals
1. 偶数のセットは $L_{\omega + 1}$ にあり、$L_\omega$ にはないので、$\omega \in Z$ になります。セット $\mathrm{Tr}$ は $L_{\omega + 2}$ にあり、$L_{\omega + 1}$ には含まれていないため、$\omega + 1 \in Z$ になります。
2. $\mathbf{L}$ では、文 $\mathbf{V} = \mathbf{L}$ は true です。したがって、$\mathbf{L}$ で読み取られる @exr:cstr-h-omega-one は、$\mathbf{L}$ の $\omega$ の各サブセットが $\beta = \omega_1^{\mathbf{L}} = \omega_1$ の $L_\beta$ にあることを示します。 $Z$ が可算であるとします。 $\omega_1$がレギュラーなので、$\gamma > \omega$、$Z \subseteq \gamma$と合わせて$\gamma < \omega_1$もございます。次に、$\gamma + 1$ から $\omega_1$ までのどのステージも $\omega$ の新しいサブセットを取得しないため、$\mathcal{P}(\omega) \cap \mathbf{L} \subseteq L_\gamma$ になります。現在は $\gamma < \omega_1^{\mathbf{L}}$ なので、$\gamma$ は $\mathbf{L}$ で数えられます。 $\mathbf{L}$ の @prop:cstr-levels のパート 4 により、$L_\gamma$ も $\mathbf{L}$ で数えられます。したがって、$\mathbf{L}$ では、$\omega$ の冪集合は可算です。これは、$\mathbf{L}$ のカントールの定理と矛盾します。
:::

::: solution exr:cstr-quantifiers
|量化子 | $V_3$ のサブセット |何個 |
|---|---|---|
| 0 | $\emptyset$、$V_3$ | 2 |
| 1 | $\{0\}$、$\{1\}$、$\{0, 1\}$、$\{\{1\}, 2\}$、$\{1, \{1\}, 2\}$、$\{0, \{1\}, 2\}$ | 6 |
| 2 | $\{\{1\}\}$、$\{2\}$、$\{0, \{1\}\}$、$\{0, 2\}$、$\{1, \{1\}\}$、$\{1, 2\}$、$\{0, 1, \{1\}\}$、$\{0, 1, 2\}$ | 8 |

セットとその補数は同じ行にあります。手作業でペアのセルから最初の 2 行を取得します。$\exists y\ x \in y$ は $\{0, 1\}$ を与え、$\exists y\ y \in x$ は $\{1, \{1\}, 2\}$ を与えます。 3セット目は$\{x : x \text{ is not related to some } y \ne x\} = \{0, \{1\}, 2\}$です。これら 3 つのセットと $V_3$ の和集合と補数は、最初の 2 行の 8 セットになります。セクション 2.1 の式には、他のそれぞれに対して最大 2 つの量化子があります。パッケージ `examples/F9/constructible` の関数 `TestCensus` および `TestShortFormulas` はテーブルをチェックします。
:::

::: solution exr:cstr-lean
```lean
import Mathlib.ModelTheory.Definability

open FirstOrder

example {L : Language} {M : Type*} [L.Structure M] [Finite M] (s : Set M) :
    (Set.univ : Set M).Definable₁ L s := by
  have single (a : M) : (Set.univ : Set M).Definable₁ L {a} :=
    ⟨(Language.Term.var 0).equal (Language.Constants.term (L.con ⟨a, trivial⟩)), by
      ext v; simp⟩
  induction s, Set.toFinite s using Set.Finite.induction_on with
  | empty => exact Set.definable_empty
  | insert _ _ ih => exact (single _).union ih
```

最初のステップでは、パラメータ $a$ を使用した式 $x_0 = a$ によって、1 つの要素 $a$ を含むセットが定義可能であることを示しています。次に、有限集合 $s$ に対して帰納法を使用します。空のセットは定義可能であり、2 つの定義可能なセットの結合も定義可能です。これは@prop:cstr-def-basicのパート3の証明です。
:::

::: solution exr:cstr-inner-model-test
1. @prop:absm-axiom-testsを使用しています。推移性クラス $N$ では拡張性と基礎が真であり、仮説により分離が真です。 $N$ には $\omega$ が含まれるため、無限大が true になります。他の公理ごとに、$N$ の特定の要素を含む $N$ の 1 つの要素 $y$ が必要です。これらが $\mathbf{V}$ のセット $x$ を形成するだけで十分です。次に、$x \subseteq N$、一部の $y \in N$ については $x \subseteq y$。
- *ペアリング:* $x = \{a, b\}$ と $a, b \in N$。
- *結合:* $x = \bigcup A$ と $A \in N$。 $N$ は推移的であるため、$x \subseteq N$ になります。
- *冪集合:* $x = \mathcal{P}(A) \cap N$。
- *置換:* $x$ は、式が $A$ の要素に与える値 $z \in N$ のセットです。 $\mathbf{V}$に置き換えで存在します。

したがって、$N$ は、すべての順序数を含み、ZF を満たす推移的クラスです。
2. $N$ を内部モデル、$x \subseteq N$ をセットとします。 $\beta$ を、$x$ のすべての要素のランクより上の順序数とします。 $N$、@prop:absm-recursive-notionsによるランクは絶対です。したがって、$N$ には、$N$ が $V_\beta$ を呼び出すセットが含まれており、これは $V_\beta \cap N$ です。これは $N$ の要素であり、$x$ はそのサブセットです。
:::

::: solution exr:cstr-dc
1. $N = \mathbf{L}(\mathbb{R})$と書きます。セット $\mathbb{R}$ は、$N$ の $\omega$ の累乗セットであるため、パラメーターなしで $N$ に定義されます。セクション 2.8 と同様に、$s_\xi$ を順序数の $\xi$ 番目の有限シーケンスとします。 $r \in \mathbb{R}$ の場合、$s_\xi = (\beta, n, \gamma_1, \dots, \gamma_k)$ および $x$ が $V_\beta \cap N$ の唯一の要素である場合は、$F(\xi, r) = x$ とします。
$$ (V_\beta \cap N, \in) \models d(n)[x, r, \gamma_1, \dots, \gamma_k] . $$
それ以外の場合はすべて、$F(\xi, r) = \emptyset$ とします。 @lem:cstr-od-meaning と同様に、$N$ を反映すると、$x$ が、パラメータとして順序数と 1 つの実数を含む式 $N$ を満たす $N$ の唯一の要素である場合、$x$ は $F$ の値になります。

$\alpha$ の帰納法により、各 $x \in L_\alpha(\mathbb{R})$ が $F$ の値であることを示します。 $\alpha = 0$ の場合、セット $x$ は $\mathbb{R}$、実数、または自然数です。限界は明らかです。 $x = D(L_\alpha(\mathbb{R}), d(n), a)$ を $a_1, \dots, a_k$ の値にします。誘導によって$a_i = F(\xi_i, r_i)$。 $p$ を定義可能な $\omega \times \omega$ から $\omega$ への全単射とし、$r = \{p(i, m) : 1 \le i \le k,\ m \in r_i\}$ とします。この 1 つの本物はすべての $r_i$ を返します。したがって、$x$ は、$N$ にとってステージ $L_\alpha(\mathbb{R})$ が絶対であるため、順序数 $\alpha, n, \xi_1, \dots, \xi_k$ と実際の $r$ によって $N$ で名前を付けることができます。
2. $x \in X$ と $r \in \mathbb{R}$ とします。 $\xi$ と $F(\xi, r) \in X$ および $x \mathrel{R} F(\xi, r)$ がある場合、最小のものを選択し、$g(x, r) = F(\xi, r)$ とします。そうでない場合、$g(x, r)$ は定義されません。関数 $g$ は $N$ にあります。各 $x \in X$ には、$x \mathrel{R} y$ を含む $y \in X$ があり、一部の $\xi$ および $r$ には $y = F(\xi, r)$ があります。したがって、各 $x$ には $r$ があり、$g(x, r)$ が定義されます。

$P$ を、$g(x, r)$ が定義されているペア $(x, r)$ のセットとする。各 $(x, r) \in P$ には、$(x', r') \in P$ と $x' = g(x, r)$ のペアがあります。 $\mathbf{V}$ の依存選択により、各 $n$ に対して $(x_n, r_n) \in P$ と $x_{n + 1} = g(x_n, r_n)$ のペアが存在します。セットの$r = \{p(n, m) : m \in r_n\}$は本物なので$r \in N$になります。 $N$ では、$x_0$、$r$、および $g$ からの再帰を実行します。つまり、$r$ から $r_n$ を読み取り、$x_{n + 1} = g(x_n, r_n)$ にさせます。したがって、シーケンス $(x_n)$ は $N$ 内にあり、各 $n$ については $x_n \mathrel{R} x_{n + 1}$ になります。選択は $\mathbf{V}$ で行われ、1 つの実数ですべてが $N$ に引き継がれます。
:::

::: solution exr:cstr-goedel-operations
1. $\{(0, 1), (0, 2), (1, 2)\}$。
2. $E_2 = E(A \times A)$ にしましょう。その逆は $\{(v, u) \in A \times A : u \in v\}$ です。まずは$i < j$を取り上げます。 $i > 1$ の場合、$A^{i-1} \times E_2$ は $(p, (x_i, x_j))$ と $x_i \in x_j$ のペアで構成され、$R$ はそれを $((p, x_i), x_j)$ のペアのセットに変換します。 $i = 1$ の場合は、$E_2$ を維持します。これで、$(q, x_j)$と$q = (x_1, \dots, x_i)$のペアの$X$セットができました。 $Q(X \times A)$ セットは、$((q, y), x_j)$ と $(q, x_j) \in X$ および $y \in A$ のペアで構成されます。したがって、最後のエントリの前に新しいエントリが配置されます。これを $j - i - 1$ 回行います。次に、正しい $n - j$ 倍から $A$ を掛けます。 $i > j$ の場合、$E_2$ の逆から始めて、$i$ と $j$ の役割を交換します。
3. $\varphi$ を $\neg$、$\wedge$、$\exists$ と書くこともあります。 $A$ は推移的であるため、$x_i = x_j$ は $\neg \exists z\, \neg (z \in x_i \leftrightarrow z \in x_j)$ に置き換えることができます。バインドされた変数を変更することで、$(x_1, \dots, x_n)$ に関する式内の各量化子が変数 $x_{n + 1}$ をバインドすると仮定できます。 $[\varphi]_n \subseteq A^n$ を、$\varphi$ が true となるタプルのセットとする。次に、$[x_i \in x_i]_n = \emptyset = A \setminus A$、およびその他の原子式はパート 2 です。また、$[\neg \varphi]_n = A^n \setminus [\varphi]_n$、および $[\varphi \wedge \psi]_n = [\varphi]_n \cap [\psi]_n$、ただし $X \cap Y = X \setminus (X \setminus Y)$。 $A^{n + 1}$ のタプルは $A^n$ のタプルと $A$ の要素のペアであるため、最後に $[\exists x_{n + 1}\, \psi]_n = \operatorname{dom}([\psi]_{n + 1})$ です。
4. $\varphi$ がパラメータ $p_1, \dots, p_k$ を持つセット $D \subseteq A$ を定義するとします。パラメータが$x_1, \dots, x_k$の値、要素が$x_{k + 1}$の値になるように書きます。 $k = 0$の場合は$D = [\varphi]_1$。 $k \ge 1$ の場合、タプル $\bar{p} = (p_1, \dots, p_k)$ はペア $\{X, Y\}$ によるエントリから取得され、$P = \{\bar{p}\} = \{\bar{p}, \bar{p}\}$ も同様です。セット $S = [\varphi]_{k + 1} \cap (P \times A)$ は、$(\bar{p}, b)$ と $b \in D$ のペアで構成されます。ということで$D = \operatorname{dom}(S^{-1})$。

数式は有限の種類のステップで構築されるため、すべての数式には 8 つの演算で十分です。各演算は 1 つの $\Delta_0$ 式で与えられます。したがって、この方法では、真の関係なしで $\mathbf{L}$ につながります。
:::

::: solution exr:cstr-hod-hod
1. $\mathbf{L}$ の場合、$x \in \mathbf{L}$ と $x \in L_\alpha$ を組み合わせて、$L_\alpha^{\mathbf{L}} = L_\alpha$ を使用します。したがって、$x \in \mathbf{L}$ の理由は、$\mathbf{L}$ にも見られる事実です。 $x \in \mathbf{HOD}$ の場合、その理由は名前です。$x$ は、$(V_\beta, \in) \models \varphi[x, \bar{\gamma}]$ を持つ $V_\beta$ の唯一の要素です。セットの $V_\beta$ は $\mathbf{HOD}$ にある必要はありません。 $\mathbf{HOD}$ が $V_\beta$ と呼ぶものは、小さいセットの $V_\beta \cap \mathbf{HOD}$ です。 $\varphi$ は、別の要素、複数の要素、またはまったく真ではない可能性があります。したがって、ステージ $V_\beta$ は冪集合に依存するため、「ステージは絶対である」というステップは中断されます。セット $x$ は $\mathbf{HOD}$ にありますが、その名前は $\mathbf{V}$ でのみ機能する可能性があります。
2. $\mathbf{HOD}$ は @thm:cstr-hod によって ZF を満たします。 ZF は $\mathbf{L} \subseteq \mathbf{HOD}$ を証明します。この定理を $\mathbf{HOD}$ で読み取ると、$\mathbf{L}^{\mathbf{HOD}} \subseteq \mathbf{HOD}^{\mathbf{HOD}}$ が得られます。 @thm:cstr-minimal、$\mathbf{L}^{\mathbf{HOD}} = \mathbf{L}$ による。 $\mathbf{HOD}^{\mathbf{HOD}}$ は $\mathbf{HOD}$ の要素で構成されているため、2 番目の包含は明らかです。
3. はい。 $\mathbf{L}$ では、文 $\mathbf{V} = \mathbf{L}$ は true であり、@exr:cstr-v-l-hod によって $\mathbf{V} = \mathbf{HOD}$ を意味します。

[@mcaloon1974] により、シーケンス $\mathbf{HOD}$、$\mathbf{HOD}^{\mathbf{HOD}}, \dots$ は最初の項で停止する必要はありません。証明には強制法力が使われますが、ここでは説明しません。
:::
