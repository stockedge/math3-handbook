---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:lsk-compactness
1. いいえ、有限部分集合 $\{ \lambda_{100}, \neg \lambda_{100} \}$ にはモデルがないため、$T$ は有限充足可能ではなく、モデルもありません。 @thm:lsk-compactness の証明により、$\bot$ の導出が見つかり、その開いた仮定がそのような有限のサブセットを形成します。
2. 有限サブセットは有限個の定数 $c_i$ を指し、同じ数の要素とそれらの個別の値を持つ構造がそのモデルです。つまり、$T$ にはモデルがあります。 1 つのモデルは $\mathbb{N}$ で、$c_i$ は $i$ として解釈されます。
3. $T$ のモデルはそのサブセット $T_0$ のモデルであるため、$\sigma$ を満たします。
:::

::: answer chk:lsk-uses
1. これは、以前から知られていた $(\mathbb{N}, <)$ などの無限の線形順序を与えます。
2. はい。特性 $0$ の場では、$1 + 1 \neq 0$ は逆関数を持ち、$x + x = (1 + 1) \cdot x = 0$ は $x = 0$ を与えます。 $p > 2$の$\mathbb{F}_p$でも同様です。 $\mathbb{F}_2$ では、要素 $x = 1$ は $x + x = 0$ および $x \neq 0$ を満たします。したがって、@prop:lsk-char-p が $N = 2$ で予測するように、$\sigma$ はすべての $p > 2$ に当てはまります。
3. 文 $\forall x \, (x < x + x \vee x = x + x)$ は $\mathfrak{N}$ で true であるため、$\mathfrak{M}$ の $c \leq c + c$、および $c + c$ はすべての数字の上にあります。 $\forall x \, \exists y \, (y + y = x \vee S(y + y) = x)$ という文は $\mathfrak{N}$ で true であるため、そのような $d$ は $\mathfrak{M}$ に存在します。
:::

::: answer chk:lsk-ultraproducts
1. $U$ を $I$ の限外フィルターにします。次に、$I = \{0\} \cup \{1\} \cup \{2\}$ は $U$ 内にあるため、共用体のプロパティにより、セット $\{i\}$ の 1 つが $U$ 内にあり、$U$ が $i$ の主要なウルトラフィルターになります。
2. 偶数列のセットまたは奇数列のセットのいずれかが $U$ にあります。最初のケースでは要素は $\bar{0}^{\mathfrak{M}}$ に等しく、2 番目のケースでは $\bar{1}^{\mathfrak{M}}$ に相当します。文 $\forall x \, (x < \bar{2} \to (x = \bar{0} \vee x = \bar{1}))$ は $\mathfrak{N}$ で true であり、要素は各列の $\bar{2}$ の下にあるため、@thm:lsk-los によって 2 つのうちの 1 つになります。
3. $\Delta$ の主限外フィルターによるウルトラ積は、$\Delta$ のモデルである $\mathfrak{A}_\Delta$ と同型ですが、$T$ のモデルである必要はありません。その限外フィルターには、$\sigma \notin \Delta$ の $X_\sigma$ は含まれていません。
:::

::: answer chk:lsk-elementary
1. いいえ。$\exists x \, \forall y \, (x = y \vee x < y)$ という文は、$(\mathbb{N}, <)$ では true、$(\mathbb{Z}, <)$ では false です。
2. $A = \{ a_1, \dots, a_n \}$ にしましょう。式 $\exists y \, (\neg y = x_1 \wedge \dots \wedge \neg y = x_n)$ は、$a_1, \dots, a_n$ の $\mathfrak{A}$ では false であるため、$\mathfrak{B}$ では false になります。したがって、各 $b \in B$ は、いくつかの $a_i$ および $B = A$ と等しくなります。
3. 間隔 $(1, 2)$。 $h(x) = x$ を $[1, 2]$ の外に、$h(x) = 1 + \frac{x - 1}{2 (\sqrt{2} - 1)}$ を $[1, \sqrt{2}]$ に、$h(x) = \tfrac{3}{2} + \frac{x - \sqrt{2}}{2 (2 - \sqrt{2})}$ を $[\sqrt{2}, 2]$ にします。
:::

::: answer chk:lsk-downward
1. 各 $a_i$ は、あるステージ $A_{k_i}$ にあります。 $k$ を最大の $k_i$ とします。段階が増えるので、$a_i$は全て$A_k$に収まります。
2. $\mathbb{Q} \cup \{ \sqrt{2} \}$をご注文でセットしてください。その要素の有限集合 $F$ と実数 $b$ の場合、$F$ にブレークポイントを持つ @ex:lsk-q-in-r のようなマップは、$F$ を修正し、$b$ を有理数に送信します。したがって、@exr:lsk-automorphisms のように、タルスキー-ヴォート検定が成り立ちます。
3. $(\mathbb{N}, <)$のみ。 $\mathfrak{A} \preccurlyeq (\mathbb{N}, <)$にしましょう。式 $\forall z \, \neg (z < y)$ には証人 $0$ が 1 人いるため、テストでは $0$ が $A$ になります。 $a \in A$ の場合、式 $a < y \wedge \forall z \, \neg (a < z \wedge z < y)$ には証人 $a + 1$ が 1 人いるため、$a + 1 \in A$ になります。誘導により$A = \mathbb{N}$。
:::

::: answer chk:lsk-upward
1. 有限サブセットには多くの文 $\neg d_k = d_l$ が含まれる場合があり、それらの定数には $A$ の個別の値が必要です。 $A$ に $m$ 要素がある場合、$\operatorname{Th}(\mathfrak{A}_A)$ には「正確に $m$ 要素」という文が含まれており、$m + 1$ の個別の定数 $d_k$ を使用すると、セット $\Sigma$ にはモデルがありません。
2. $A$ に $m$ 要素がある場合、$\mathfrak{A}$ は文 $\lambda_m \wedge \neg \lambda_{m + 1}$ を満たします。したがって、$\mathfrak{B}$ はそれを満たし、$B$ は $m$ 要素を持ち、$A \subseteq B$ は $A = B$ を与えます。
3. 両方ともそうです。 @thm:lsk-upward は数えられないモデルを与えます。可算モデルの場合、定数 $c$ と $d$ を追加し、各 $n$ に対して文 $c < d$ と「$c$ と $d$ の間に少なくとも $n$ 要素がある」を追加します。各有限部分にはモデル $(\mathbb{Z}, <)$ があるため、@thm:lsk-compactness と @cor:henk-countable-model により可算モデルが存在します。これは、2 つの要素の間に有限個の要素のみが存在する $(\mathbb{Z}, <)$ と同型ではありません。
:::

::: answer chk:lsk-limits
1. $c_0 = 3$、$c_1 = 2$、$c_2 = 1$、$c_3 = 0$。
2. はい。線形順序の公理に $\exists x \, \forall y \, (x = y \vee x < y)$ という文を追加します。
3. 「モデルなし」から「一貫性がない」へのステップ。これは完全性定理を使用しており、@sec:lsk-limits は、2 次論理には完全な有限導出を持つ証明システムがないことを示しています。
:::

## 演習

::: solution exr:lsk-small-claims
1. そうでないと仮定してください。次に、各 $n$ に対して、セット $T \cup \{ \neg \sigma, \lambda_n \}$ にモデルがあります。したがって、$T \cup \{ \neg \sigma \} \cup \{ \lambda_n : n \geq 1 \}$ の各有限サブセットにはモデルがあり、@thm:lsk-compactness までにセット全体にモデルが 1 つあります。これは、$\sigma$ が false である $T$ の無限モデルです。
2. $i \neq j$ に定数 $c, c_0, c_1, \dots$ と文 $c_i < c$ および $\neg c_i = c_j$ を追加します。有限部分は、$c_i$ の明確な小さい値と $c$ の大きな値により、$(\mathbb{N}, <)$ で満たされます。定数を除いたすべてのモデルは $\operatorname{Th}(\mathbb{N}, <)$ のモデルであり、$c$ の値の下には無限に多くの要素があります。
3. $i \neq j$ に定数 $c_i$ と文 $P(c_i)$ および $\neg c_i = c_j$ を追加します。有限部分は $m$ 定数を指し、$P$ が $m$ 要素を持つ $T$ のモデルで満たされます。コンパクトさによって、セット全体にモデルがあり、その中で $P$ は無限です。
:::

::: solution exr:lsk-q-substructures
$(\mathbb{Z}, <)$ は異なります。$\exists y \, (x_1 < y \wedge y < x_2)$ は、$0, 1$ の $\mathbb{Q}$ では true、$\mathbb{Z}$ では false です。設定された $\{0\}$ は次のとおりではありません。$0$ の $\mathbb{Q}$ では $\exists y \, (y < x)$ が true です。正の有理数と$(0, 1)$の有理数です。 $F$ を部分構造の要素の有限集合とし、$b \in \mathbb{Q}$ とします。有限の多くの区間で線形であり、有理ブレーク ポイントとそれらの有理値を持つマップは、$(\mathbb{Q}, <)$ からそれ自体への同型写像です。 @ex:lsk-q-in-r のように、$F$ を固定し、$b$ を部分構造に送信するようなマップを選択します。 $F$ が空の場合、変換 $x \mapsto x - b + \tfrac{1}{2}$ が機能します。次に@exr:lsk-automorphismsを適用します。
:::

::: solution exr:lsk-finite-filters
$G$ を $I$ の適切なフィルターにします。メンバーの数は有限であるため、すべてのメンバーの交差 $X$ は $G$ にあり、$G$ が適切であるため、$X \neq \emptyset$ になります。 $X$ の各スーパーセットは $G$ にあり、$G$ の各メンバーには $X$ が含まれます。したがって、$G$ は $X$ の主要なフィルターです。逆に、空ではない各 $X$ は適切なフィルターを提供します。したがって、$2^n - 1$ の適切なフィルターがあり、$X$ に 1 つの要素がある場合、$G$ はまさにウルトラフィルターとなり、$n$ ウルトラフィルターになります。 $I = \{0, 1, 2\}$ の場合、7 つのフィルターは $\{0\}$、$\{1\}$、$\{2\}$、$\{0, 1\}$、$\{0, 2\}$、$\{1, 2\}$、$I$ のフィルターであり、最初の 3 つはウルトラフィルターです。
:::

::: solution exr:lsk-finite-ultrapower
値を $v_1, \dots, v_m$ とする $a \colon I \to A$ とします。この場合、$I$ はセット $a^{-1}(v_j)$ の和集合であるため、そのうちの 1 つは $U$ にあり、$a \sim_U$ は定数関数 $v_j$ にあります。対角線マップがオンになります。これは基本的な埋め込み (@prop:lsk-diagonal) であるため、単射的です。 on である基本的な埋め込みは同型写像です。
:::

::: solution exr:lsk-finite-variants
1. このようなセットには、$m$ ごとに $2m$ 要素を持つモデルが含まれるため、@prop:lsk-large-finite-models によって無限のモデルが存在することになります。
2. 構造体は、各 $n$ に少なくとも $n$ 要素がある場合に、すべての $\lambda_n$ を正確に満たします。有限の多くの文がモデルとして無限の構造を持っている場合、それらの接続詞はそのような文の 1 つになりますが、@prop:lsk-finite-not-axiomatizable はこれを除外します。
:::

::: solution exr:lsk-char-zero
有限集合がそうなると仮定し、$\sigma$ をそのメンバーの論理積とします。この場合、特性 $0$ の各フィールドで $\sigma$ が真となります。 @prop:lsk-char-p では、各大きな素数 $p$ の $\mathbb{F}_p$ にも当てはまります。ただし、$\mathbb{F}_p$には$0$の特徴がないため、セットのモデルではありません。
:::

::: solution exr:lsk-shifted-n
マップ $n \mapsto n - 1$ は、$\mathbb{N} \setminus \{0\}$ から $\mathbb{N}$ への全単射であり、順序が保たれているため、同型写像であり、$\mathfrak{A} \equiv \mathfrak{B}$ による @thm:fol-isomorphism-invariance です。 $\varphi(x) = \neg \exists y \, (y < x)$ と $a = 1$ にしましょう。次に、$1$ は $A$ の最小要素であるため、$\mathfrak{A} \models \varphi[1]$ になります。また、$0 < 1$ であるため、$\mathfrak{B} \models \varphi[1]$ は失敗します。テストでは、$1$ での $\exists y \, (y < x)$ の証人 $0$ が見つかりません。
:::

::: solution exr:lsk-char-p-converse
特性 $0$ の各フィールドで $\sigma$ が false であるとします。すると、$\neg \sigma$ はそれぞれの値で真となり、@prop:lsk-char-p により、特性 $p > N$ の各フィールドで $\neg \sigma$ が真となるような $N$ が存在します。これは、無限集合内の素数 $p > N$ の仮説と矛盾します。例として $\sigma = \exists x \, (x \cdot x = 1 + 1)$ を取り上げます。 $\mathbb{Q}$ では false、$\mathbb{R}$ では true です。 $2$ が $\mathbb{F}_p$ の正方形である場合、それは $\mathbb{F}_p$ のコピーを含む特性 $p$ の各フィールドの正方形です。このような $p$ は無限にあります。素数 $p_1, \dots, p_k$ が与えられたとき、$P$ をその積とし、$q$ を $2 P^2 - 1$ の素因数とします。この場合、$q$ は奇数であり、$p_i$、および $q$ を法とする $2 \equiv (P^{-1})^2$ のそれぞれとは異なります。
:::

::: solution exr:lsk-compute
素数 $p < 200$ には、$46$ 素数があります。データ:

- $\neg (1 + 1 = 0)$ は $p = 2$ でのみ失敗します。
- $\exists x \, (x \cdot x = 1 + 1)$ は、$25$ 素数、特に $3, 5, 11, 13$ と $197$ で失敗します。
- $\exists x \, (x \cdot x + 1 = 0)$ は、$24$ 素数、特に $3, 7, 11, 19$ と $199$ で失敗します。
- $\exists x \, (x \cdot x + 1 + 1 = 0)$ は、$25$ 素数、特に $5, 7, 13, 23$ と $199$ で失敗します。
- 最後の 3 つの論理和は、すべての $46$ 素数に当てはまります。
- $\exists x \, \exists y \, (x \cdot x + y \cdot y + 1 = 0)$ はすべての $46$ 素数を保持します。
- $\forall x \, (x \cdot x \cdot x = x)$ は、$2$ および $3$ でのみ成立します。
- $\forall x \, \exists y \, (y \cdot y \cdot y = x)$ は、$21$ 素数、つまり $7$ から $199$ の範囲内の $p \equiv 1 \pmod 3$ を持つ素数 $p$ で失敗します。
- 逆数に関する文は、すべての $46$ 素数に当てはまります。

データ内のすべての大きな $p$ に対して成立する文は、$\neg (1 + 1 = 0)$、論理和、$x \cdot x + y \cdot y + 1$ を含む文、および逆元の文です。このうち、$\neg (1 + 1 = 0)$とその逆の文は$\mathbb{Q}$で成立します。 $\mathbb{Q}$ では論理和と $x \cdot x + y \cdot y + 1$ の文が失敗するため、@prop:lsk-char-p の逆が失敗することが再度示されます。 $\mathbb{F}_p$ では、正方形ではない 2 つの要素の積は正方形であるため、論理和が成り立ちます。また、$(-1) \cdot 2 = -2$ でも成り立ちます。立方体マップ $x \mapsto x^3$ は、代数の事実である $3$ が $p - 1$ を除算しないときの $\mathbb{F}_p$ の全単射であり、これはパターンを説明します。
:::

::: solution exr:lsk-ultrapower-order
列 $i$、$d(i) + d(i) = 2i = e(i)$ では、$d + d = e$ がすべての列で成立します。 $d(i) < e(i)$ は $i \geq 1$ に対して成り立ち、このセットには有限の補数があるため、$U$ になります。 @thm:lsk-los により、$i$ を含む列 $i$ のセットが $U$ に存在する場合、$d$ は $\mathfrak{M}$ の $\exists y \, (y + y = x)$ を正確に満たします。それ以外の場合、奇数の $i$ のセットは $U$ にあり、$d$ は $\exists y \, (S(y + y) = x)$ を満たします。
:::

::: solution exr:lsk-los-forall
$X = \| \psi[\vec{a}] \|$ および $Y = \| \chi[\vec{a}] \|$ と書きます。次に$\| (\psi \to \chi)[\vec{a}] \| = (I \setminus X) \cup Y$。共用体とパート 4 の性質により、それは $X \notin U$ または $Y \in U$ のとき、正確に $U$ にあります。帰納法の仮説によれば、ウルトラ積では $\psi$ が失敗するか、$\chi$ が成立します。 $\leftrightarrow$ の場合、セットは $(X \cap Y) \cup ((I \setminus X) \cap (I \setminus Y))$ です。これは、$X$ と $Y$ の両方が $U$ に存在するか、両方が存在しない場合に、まさに $U$ に存在します。 $\forall y \, \psi$ の場合、$Z$ を $i$ のセットとし、$\psi$ が $\vec{a}(i)$ と各 $b \in A_i$ で成り立つようにします。 $Z \in U$ の場合、製品 $\| \psi[\vec{a}, b] \| \supseteq Z$ の各 $b$ は $U$ にあるため、$\psi$ は各 $[b]$ の $[b]$ に保持されます。 $Z \notin U$の場合は$I \setminus Z \in U$。 $i \notin Z$ の場合は $\vec{a}(i), b(i)$ で $\psi$ false の $b(i) \in A_i$ を選択し、$i \in Z$ の場合は任意の $b(i)$ を選択します。次に、$\| \psi[\vec{a}, b] \|$ は $I \setminus Z$ を満たさないため、$U$ には含まれず、$\psi$ は $[b]$ で失敗します。 $\neg$、$\to$、$\leftrightarrow$、および $\forall$ のケースではパート 4 が使用されており、限外フィルターではないフィルターでは失敗します。
:::

::: solution exr:lsk-automorphisms
$\mathfrak{B} \models \varphi[a_1, \dots, a_n, b]$ を $a_i \in A$ および $b \in B$ とします。 $h$ が $F = \{ a_1, \dots, a_n \}$ を $h(b) \in A$ で修正します。 @thm:fol-isomorphism-invariance、$\mathfrak{B} \models \varphi[a_1, \dots, a_n, h(b)]$ により、タルスキー-ヴォート検定が成立します。 @ex:lsk-q-in-r は、$(\mathbb{Q}, <) \subseteq (\mathbb{R}, <)$ に対してそのようなマップ $h$ を構築し、@exr:lsk-q-substructures のソリューションは、$\mathbb{Q}$ のサブセットに対してそれを行います。
:::

::: solution exr:lsk-elementary-union
$A$ の各タプルは 1 つの $A_k$ 内にあるため、$\mathfrak{A}$ は明確に定義され、$\mathfrak{A}_k \subseteq \mathfrak{A}$ になります。 @prop:lsk-elementary-chain、$\mathfrak{A}_k \preccurlyeq \mathfrak{A}_m$による$k \leq m$向け。 $\varphi$ の帰納法により、すべての $k$ の主張を同時に証明します。原子式は @prop:fol-substructure-qf から得られ、接続詞は帰納法の仮説から得られます。 $\varphi = \exists y \, \psi$ と $\vec{a}$ を $A_k$ にします。仮説によれば、$\mathfrak{A}_k$ の $A_k$ の証人は、$\mathfrak{A}$ の証人になります。 $\mathfrak{A} \models \psi[\vec{a}, b]$ と $b \in A_m$、$m \geq k$、仮説による $\mathfrak{A}_m \models \psi[\vec{a}, b]$ の場合、$\mathfrak{A}_m \models \varphi[\vec{a}]$、$\mathfrak{A}_k \preccurlyeq \mathfrak{A}_m$ から $\mathfrak{A}_k \models \varphi[\vec{a}]$ になります。 $\forall$の場合も$\neg \exists y \, \neg \psi$と同様です。
:::

::: solution exr:lsk-finite-below
$T$ がそのようなセットであるとします。すると、$(\mathbb{N}, <)$ は $T$ のモデルになります。 $i \neq j$ に定数 $c, c_0, c_1, \dots$ と文 $c_i < c$ および $\neg c_i = c_j$ を追加します。有限部品には、$c$ の値が大きいモデル $(\mathbb{N}, <)$ があります。集合全体のモデルには、その下に無限に多くの要素を持つ要素があり、矛盾しています。各要素がその下に有限個の要素を持つ線形順序は、適切な順序です。空ではないサブセットでは、要素 $x$ を取得します。 $x$ 以下のサブセットの有限多数の要素のうち最小のものがサブセット内にあります。逆は失敗します。すべての数値の上に 1 つの要素が追加された $\mathbb{N}$ は順序が良く、新しい要素の下には無限に多くの要素があります。
:::

::: solution exr:lsk-connected
$T$ がモデルとして接続されたグラフを持っているとします。 $\delta_0$ を $\neg c = d$、$\delta_1$ を $\neg E(c, d)$ とし、$n \geq 2$ を $\delta_n$ とします。
$$ \neg \exists x_1 \cdots \exists x_{n - 1} \, (E(c, x_1) \wedge E(x_1, x_2) \wedge \dots \wedge E(x_{n - 1}, d)) . $$
$T \cup \{ \delta_n : n \geq 0 \}$ の有限サブセットには、$n \leq m$ の場合のみ $\delta_n$ が含まれます。頂点が $0, 1, \dots, m + 1$ で、エッジが $i$ と $i + 1$ の間、$c = 0$ と $d = m + 1$ であるパスを選択します。つながっていて、$0$から$n$の長さの歩行は最大でも$n$ステップしか移動しないので、$n \leq m$の$m + 1$には届きません。コンパクトさにより、セット全体にモデルが含まれています。仮説により接続されたグラフですが、$c$と$d$には歩行が結合されておらず、矛盾しています。
:::

::: solution exr:lsk-los
式 $(\psi \vee \chi)$、$(\psi \to \chi)$、$(\psi \leftrightarrow \chi)$、および $\forall y \, \psi$ は、$\neg (\neg \psi \wedge \neg \chi)$、$\neg (\psi \wedge \neg \chi)$、2 つの意味の結合、および $\neg \exists y \, \neg \psi$ と同等です。等価な公式は、同じセット $\| \cdot \|$ を持ち、ウルトラパワーでも同じ真理を持ちます。したがって、$\neg$、$\wedge$、および $\exists$ で構築された式の主張を証明するだけで十分であり、@thm:lsk-los の証明はこれら 3 つのケースを扱います。ウルトラパワーの場合、各列は $\mathfrak{B}$ であるため、セットは $\{ i : \mathfrak{B} \models \varphi[a_1(i), \dots, a_n(i)] \}$ になります。
:::

::: solution exr:lsk-skolem
$J_0 = \mathbb{N}$ にしましょう。 $J_k \cap S_k$ が無限の場合は $J_{k + 1} = J_k \cap S_k$ とし、そうでない場合は無限である $J_{k + 1} = J_k \setminus S_k$ とします。 $j_k > j_{k - 1}$ で $j_k \in J_{k + 1}$ を選択し、$J = \{ j_0, j_1, \dots \}$ にします。各 $k$ について、要素 $j_m$ と $m \geq k$ は $J_{k + 1}$ 内にあるため、$J$ の有限数を除くすべての要素が $S_k$ 内にあるか、有限数を除くすべてがその外側にあります。限られた数の $J$ 要素を除くすべての要素がリストに含まれる場合、リスト内のセットをラージと呼びます。リスト内のセットでは、セットとその補数のうちの 1 つが大きく、2 つの大きなセットの共通部分が大きくなります。 @thm:lsk-los の証明にはこれらのプロパティが使用されます。リストには帰納法を満たす各セット $\| \varphi[f_1, \dots, f_n] \|$ が含まれており、ケース $\exists$ の証人を関数の中から選択できる必要があります。最も少ない証人がそのような関数を与えると、数えられるほど多くの式や関数が現れるだけです。
:::

::: solution exr:lsk-lowenheim
$C = \{ b_0, g(b_0), g(g(b_0)), \dots \}$ にしましょう。 $\mathbb{N}$のイメージで数えられます。この言語には関係記号しかないため、$C$ は部分構造 $\mathfrak{C}$ の世界です。 $c \in C$、$g(c) \in C$、および $\mathfrak{B} \models \varphi[c, g(c)]$ の場合。 $\varphi$ には量化子がないため、$\mathfrak{C} \models \varphi[c, g(c)]$ by @prop:fol-substructure-qf。ということで$\mathfrak{C} \models \sigma$。 $\forall x \, \forall y \, \exists z \, \varphi$ の場合は、$g \colon B^2 \to B$ とステージ $C_0 = \{ b_0 \}$ および $C_{k + 1} = C_k \cup \{ g(c, c') : c, c' \in C_k \}$ を使用します。共用体は可算であり、同じ議論が適用されます。同様に、数量詞のない $\varphi$ を含む各文 $\forall x_1 \cdots \forall x_n \, \exists y \, \varphi$、およびそのような文の各有限接続詞は、モデルがある場合は可算モデルを持ちます。
:::
