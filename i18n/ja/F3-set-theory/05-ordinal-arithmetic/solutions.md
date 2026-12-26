---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:oar-addition
1. $2 + \omega = \omega$、$\omega + 2$は既に通常形態、$(\omega + 2) + \omega = \omega + (2 + \omega) = \omega \cdot 2$。
2. たとえば、$\alpha = \omega + 1$ と $\beta = \omega + 2$: $\alpha + \omega$ と $\beta + \omega$ は両方とも $\omega \cdot 2$ です。 2 つの異なる順序数 $\omega \cdot n + k$ および $\omega \cdot n + k'$ と $n \ge 1$ は同じように機能します。
3. $\omega$ の最初のコピーを $[0, \tfrac{1}{2})$ の点 $\tfrac{1}{2} \bigl( 1 - \tfrac{1}{n + 1} \bigr)$ に描画し、2 番目のコピーを $[\tfrac{1}{2}, 1)$ に描画します。 2 番目のコピーの最初のポイントである $(1, 0)$ には、その下に最初のコピー全体があり、そのすぐ下にはポイントがありません。これは順序数の $\omega$ を表します。
:::

::: answer chk:oar-multiplication
1. $3 \cdot \omega = \omega$、$\omega \cdot 3 = \omega + \omega + \omega$、$(\omega \cdot 3) \cdot \omega = \omega \cdot (3 \cdot \omega) = \omega \cdot \omega = \omega^2$。
2. $\omega \cdot (\omega + 2) = \omega \cdot \omega + \omega \cdot 2 = \omega^2 + \omega \cdot 2$。
3. $(\omega + 2) \cdot 3 = (\omega + 2) + (\omega + 2) + (\omega + 2)$。中央の各 $2 + \omega$ は $\omega$ であるため、結果は $\omega \cdot 3 + 2$ になります。
:::

::: answer chk:oar-exponentiation
1. $3^\omega = \sup_n 3^n = \omega$、$3^{\omega + 1} = 3^\omega \cdot 3 = \omega \cdot 3$、および $\omega^{1 + \omega} = \omega^\omega$ ($1 + \omega = \omega$ として)。
2. $f(0) = 1$、$f(1) = 7$、$f(2) = 4$の関数、つまり$(k_0, k_1, k_2) = (1, 7, 4)$。
3. @prop:oar-exp-laws、$(\omega^\omega)^\omega = \omega^{\omega \cdot \omega} = \omega^{\omega^2}$ のパート 3 による。
:::

::: answer chk:oar-division
1. $\omega \cdot 7 + 4 = \omega \cdot 2 \cdot 3 + (\omega + 4)$、つまり $q = 3$ と $r = \omega + 4 < \omega \cdot 2$。そして $(\omega + 1) \cdot \omega^2 = (\omega + 1) \cdot \omega \cdot \omega = \omega^2 \cdot \omega = \omega^3$、つまり $q = \omega^2$ と $r = 0$。
2. $\omega^2 - \omega = \omega^2$、$\omega + \omega^2 = \omega^2$以降。そして$(\omega^2 + \omega) - \omega^2 = \omega$。
3. いいえ: $\xi < \omega^2$ の場合は $\xi + \omega < \omega^2$、$\xi \ge \omega^2$ の場合は $\xi + \omega > \omega^2$。再度いいえ: $\xi + 1$ は後継品であり、$\omega^2$ は制限です。
:::

::: answer chk:oar-cantor-normal-form
1. $\omega \cdot 2 + 3 + \omega = \omega \cdot 2 + \omega = \omega \cdot 3$。 $(\omega^2 + 1) \cdot \omega = \omega^{2 + 1} = \omega^3$、@lem:oar-normal-arith のパート 3、または直接 $\sup_n (\omega^2 \cdot n + 1)$ として。
2. $100 = 81 + 18 + 1 = 3^4 + 3^2 \cdot 2 + 1$。
3. $\omega^\omega = (2^\omega)^\omega = 2^{\omega \cdot \omega} = 2^{\omega^2}$、数字 $1$ を含む 1 つの用語。
:::

::: answer chk:oar-computing
1. $\omega^\omega \cdot 2 + 1 < \omega^{\omega + 1}$。主要な指数が $\omega < \omega + 1$ であるため。そして2期の$1 > 0$以来の$\omega^3 \cdot 5 + \omega > \omega^3 \cdot 5 + 7$。
2. $\omega \cdot 2 + 1$ という用語が吸収され、合計は $\omega^3 + \omega^2 \cdot 4 + 3$ になります。製品の場合は、$(\omega + 1)^2 = (\omega + 1) \cdot \omega + (\omega + 1) = \omega^2 + \omega + 1$、次に $(\omega^2 + \omega + 1) \cdot (\omega + 1) = \omega^3 + \omega^2 + \omega + 1$ です。
3. はい: これは有限ツリーであるため、$\varepsilon_0$ ｘ @prop:oar-epsilon-zero の下にあります。いいえ: $\omega^{\varepsilon_0 + 1} = \varepsilon_0 \cdot \omega > \varepsilon_0 + 1$。
:::

::: answer chk:oar-goodstein
1. $100 = 3^4 + 3^2 \cdot 2 + 1$ と $4 = 3 + 1$ なので、$100 = 3^{3 + 1} + 3^2 \cdot 2 + 1$。次に$o_3(100) = \omega^{\omega + 1} + \omega^2 \cdot 2 + 1$と$B_3(100) = 4^{4 + 1} + 4^2 \cdot 2 + 1 = 1057$。
2. $2 = 2^1$ は $3$ にバンプするため、$g_1 = 2$、次に $g_2 = 1$、$g_3 = 0$ となります。順序数は $\omega$、$2$、$1$、$0$ です。
3. $g_3 = 60 = 5^2 \cdot 2 + 5 \cdot 2$ は $6^2 \cdot 2 + 6 \cdot 2 = 84$ に衝突するため、$g_4 = 83 = 6^2 \cdot 2 + 6 + 5$ になります。用語 $6$ のコピーの 1 つが数字 $5 = 6 - 1$ になり、順序数は $\omega^2 \cdot 2 + \omega \cdot 2$ から $\omega^2 \cdot 2 + \omega + 5$ になりました。
:::

## 演習

::: solution exr:oar-compute-sums
1. $3 + \omega + 5 = \omega + 5$。
2. $\omega + 3 + \omega^2 = \omega^2$。
3. $(\omega + 1) + (\omega + 1) = \omega + (1 + \omega) + 1 = \omega \cdot 2 + 1$。
4. $2 \cdot \omega \cdot 3 = \omega \cdot 3$、$2 \cdot \omega = \omega$以降。
5. $\omega \cdot 2 \cdot \omega = \omega \cdot (2 \cdot \omega) = \omega^2$。
6. $(\omega \cdot 2 + 1) \cdot 2 = \omega \cdot 2 + 1 + \omega \cdot 2 + 1 = \omega \cdot 4 + 1$。
7. $(\omega + 5) \cdot \omega = \omega^2$、@lem:oar-normal-arith のパート 3 による。
8. $\omega \cdot (\omega + 5) = \omega^2 + \omega \cdot 5$、左の分配による。
:::

::: solution exr:oar-normal-forms
1. $\omega \cdot 3 + \omega^2 \cdot 2 + \omega^3 + 4 = \omega^3 + 4$、最初の 2 つの項は吸収されます。 $(\omega^2 + \omega + 1) \cdot 3 = \omega^2 \cdot 3 + \omega + 1$、@lem:oar-normal-arith のパート 2 による。 $(\omega + 2)^2 = (\omega + 2) \cdot \omega + (\omega + 2) \cdot 2 = \omega^2 + \omega \cdot 2 + 2$。そして、$\omega^{1 + \omega} = \omega^\omega$ は $\omega^{\omega + 1}$ に吸収されるため、最後のものは $\omega^{\omega + 1}$ になります。
2. $2^{\omega + 3} = 2^\omega \cdot 2^3 = \omega \cdot 8$、および$2^{\omega \cdot 2 + 1} = (2^\omega)^2 \cdot 2 = \omega^2 \cdot 2$。
3. $\omega + 5 = 2^\omega + 2^2 + 2^0$。
:::

::: solution exr:oar-which-equalities
1. 失敗: $1 + \omega = \omega \ne \omega + 1$。
2. 失敗: $(1 + 1) \cdot \omega = \omega$、ただし $1 \cdot \omega + 1 \cdot \omega = \omega \cdot 2$。
3. 保持: @prop:oar-mul-laws のパート 3。
4. 失敗: $(2 \cdot 2)^\omega = 4^\omega = \omega$、ただし $2^\omega \cdot 2^\omega = \omega^2$。
5. 保持: @prop:oar-exp-laws のパート 2。
6. 失敗: $1 + \omega = 2 + \omega$。
7. 同じ例で失敗します: $1 < 2$ ですが、$1 + \omega = 2 + \omega$。
8. 保持: $\alpha^2 = \alpha^{1 + 1} = \alpha^1 \cdot \alpha = \alpha \cdot \alpha$。
:::

::: solution exr:oar-order-pictures
1. $\omega + 3$。
2. $3 + \omega = \omega$。
3. 最初の座標を最初に順序付けすると、セットは $3 \cdot \omega = \omega$ タイプの $3$ の $\omega$ ブロックになります。 2 番目の座標を最初に順序付けすると、$\omega \cdot 3$ タイプの $\mathbb{N}$ の $3$ コピーになります。
4. 各 $m$ について、点 $m - \tfrac{1}{n}$ は $\omega$ のコピーとして $[m - 1, m)$ を埋め、コピーは相互に続きます。型式は$\omega \cdot \omega = \omega^2$です。
5. $\omega^3$、@prop:oar-mul-type を 2 回適用するか、@prop:oar-finite-support と $F(3, \omega)$ を組み合わせます。
6. 有限集合の指標関数は、順序 @eq:oar-finite-support の集合 $F(\omega, 2)$ です。したがって、タイプは $2^\omega = \omega$ by @prop:oar-finite-support です。つまり、$A \mapsto \sum_{a \in A} 2^a$ は $\mathbb{N}$ の同型写像です。
:::

::: solution exr:oar-left-cancellation
1. $\beta \ne \gamma$ の場合は、$\beta < \gamma$、パート 3 で $\alpha + \beta < \alpha + \gamma$、つまり $\alpha + \beta \ne \alpha + \gamma$ とします。 $\alpha > 0$ の場合、@prop:oar-mul-laws のパート 4 は同様に $\alpha \cdot \beta < \alpha \cdot \gamma$ を与えます。
2. まさに$\xi < \omega$のときの$\xi + \omega = \omega$。 $\xi = n$ の場合、合計は $\sup_m (n + m) = \omega$ になります。 $\xi \ge \omega$ の場合、合計は少なくとも $\omega + \omega > \omega$ です。次に、$1 \le \xi < \omega$ のときの $\xi \cdot \omega = \omega$: $0 \cdot \omega = 0$、$n \ge 1$ の場合は $n \cdot \omega = \sup_m n \cdot m = \omega$、$\xi \ge \omega$ の場合は $\xi \cdot \omega \ge \omega \cdot \omega > \omega$。
3. $1 + \omega = 2 + \omega$ と $1 \cdot \omega = 2 \cdot \omega$、$1 \ne 2$。
:::

::: solution exr:oar-omega-plus-one-squared
1. $(\omega + 1)^2 = (\omega + 1) \cdot \omega + (\omega + 1) = \omega^2 + \omega + 1$、左の配布性と @lem:oar-normal-arith のパート 3 による。これは $\omega^2 + \omega \cdot 2 + 1$ よりも小さく、第 2 項は $\omega < \omega \cdot 2$ です。
2. 同様に $(\omega + 1)^{n + 1} = (\omega + 1)^n \cdot \omega + (\omega + 1)^n = \omega^{n + 1} + (\omega + 1)^n$ なので、帰納法では $(\omega + 1)^n = \omega^n + \omega^{n - 1} + \dots + \omega + 1$ となります。 @lem:oar-normal-bound、$\omega^n \le (\omega + 1)^n < \omega^{n + 1}$ による。 $\omega$ が限界であるため、$(\omega + 1)^\omega = \sup_n (\omega + 1)^n$、これは $\sup_n \omega^n = \omega^\omega$ と $\sup_n \omega^{n + 1} = \omega^\omega$ の間にあります。
3. $(\omega + 1)^{\omega + 1} = (\omega + 1)^\omega \cdot (\omega + 1) = \omega^\omega \cdot \omega + \omega^\omega = \omega^{\omega + 1} + \omega^\omega$。
:::

::: solution exr:oar-absorption
1. $\omega^\gamma \le \beta$ として、@thm:oar-division のパート 1 は $\beta = \omega^\gamma + \delta$ になります。次に、結合性による $\alpha + \beta = (\alpha + \omega^\gamma) + \delta = \omega^\gamma + \delta = \beta$ と @lem:oar-absorb。
2. $\alpha \cdot \omega \le \beta$と仮定し、$\beta = \alpha \cdot \omega + \delta$と書きます。次に、$\alpha + \alpha \cdot \omega = \alpha \cdot (1 + \omega) = \alpha \cdot \omega$、つまり $\alpha + \beta = \beta$ です。逆に$\alpha + \beta = \beta$とします。次に、各 $n$ に対する $\alpha \cdot n + \beta = \beta$、帰納法: $\alpha \cdot (n + 1) + \beta = \alpha \cdot n + (\alpha + \beta) = \alpha \cdot n + \beta$。つまり、@prop:oar-add-laws のパート 6 による $\alpha \cdot n \le \beta$、および $\alpha \cdot \omega = \sup_n \alpha \cdot n \le \beta$。
:::

::: solution exr:oar-two-to-omega
1. $\omega$が限界なので$2^\omega = \sup_n 2^n$。それぞれの $2^n$ は自然数、$2^n \ge n$ なので、最高値は $\omega$ になります。同じ引数が $n^\omega = \sup_m n^m$ にも機能します。
2. $2^{\omega + 1} = 2^\omega \cdot 2 = \omega \cdot 2$。 $2^{\omega \cdot 2} = 2^{\omega + \omega} = 2^\omega \cdot 2^\omega = \omega^2$。 $4^\omega = \omega$。
3. $(2^2)^\omega = 4^\omega = \omega$ と $2^{2 \cdot \omega} = 2^\omega = \omega$ は一致しますが、$2^{\omega \cdot 2} = \omega^2$ は異なります。 @prop:oar-exp-laws のパート 3 では、係数を指数の順に並べた $(2^2)^\omega = 2^{2 \cdot \omega}$ が得られます。
:::

::: solution exr:oar-no-right-division
1. $\xi < \omega$の場合は$\xi + \omega = \omega$。 $\xi \ge \omega \cdot 2$の場合は$\xi + \omega > \omega \cdot 2$。順序数 $\xi$ と $\omega \le \xi < \omega \cdot 2$ は、左引き算により $\omega + n$、および $(\omega + n) + \omega = \omega + (n + \omega) = \omega \cdot 2$ になります。
2. 先頭指数が $\beta_1$ の $\xi \ge 1$ の場合、@lem:oar-normal-arith のパート 3 は $\xi \cdot \omega = \omega^{\beta_1 + 1}$ を与えます。ただし、$\omega^1 < \omega \cdot 2 < \omega^2$、$\beta \mapsto \omega^\beta$ は厳密に増加しているため、$\omega \cdot 2$ は $\omega$ のパワーではありません。
3. $q$ が自然数であれば、$q \cdot 2 + r$ も自然数です。 $q \ge \omega$ の場合は、@prop:oar-mul-laws のパート 6 による $q \cdot 2 + r \ge \omega \cdot 2 > \omega$。
:::

::: solution exr:oar-compute-goodstein
1. $2$ のシーケンスは $2, 2, 1, 0$ で、順序数は $\omega, 2, 1, 0$ です。 $3$ のシーケンスは $3, 3, 3, 2, 1, 0$ で、順序数は $\omega + 1, \omega, 3, 2, 1, 0$ です。
2. 条件は$4, 26, 41, 60, 83, 109, 139, 173, 211, 253, 299, 348$です。基本は $11$、$g_9 = 253 = 11^2 \cdot 2 + 11$、順序数は $\omega^2 \cdot 2 + \omega$。基本は $12$、$g_{10} = 299 = 12^2 \cdot 2 + 11$、順序数は $\omega^2 \cdot 2 + 11$。 $g_0 = 2^2$、$g_3 = 60$、$g_9 = 253$では最後の桁は$0$です。これらのそれぞれの後、次の項は上位の項から基数のコピーを 1 つ取得し、最後の桁は基数から 1 を引いた値から再び始まります。
3. 条件は$5, 27, 255, 467, 775$です。それらの順序数は、$\omega^\omega + 1$、$\omega^\omega$、$\omega^3 \cdot 3 + \omega^2 \cdot 3 + \omega \cdot 3 + 3$、$\omega^3 \cdot 3 + \omega^2 \cdot 3 + \omega \cdot 3 + 2$、および $\omega^3 \cdot 3 + \omega^2 \cdot 3 + \omega \cdot 3 + 1$ です。たとえば、$255 = 4^4 - 1 = 4^3 \cdot 3 + 4^2 \cdot 3 + 4 \cdot 3 + 3$。
:::

::: solution exr:oar-division-least
1. $\beta \ge 1$ として、@prop:oar-mul-laws のパート 6 は $\beta \cdot (\alpha + 1) \ge 1 \cdot (\alpha + 1) > \alpha$ を与えます。したがって、$\xi \le \alpha + 1$ と $\alpha < \beta \cdot \xi$ のセットは空ではなく、最小要素 $\xi_0$ を持ちます。これは、すべての中で最小の $\xi$ です。
2. $\beta \cdot 0 = 0 \le \alpha$、つまり$\xi_0 \ne 0$。 $\xi_0$ が制限である場合、各 $\xi < \xi_0$ には $\beta \cdot \xi \le \alpha$ があるため、@prop:oar-mul-laws のパート 8 は $\beta \cdot \xi_0 = \sup_{\xi < \xi_0} \beta \cdot \xi \le \alpha$ になります。
3. $\xi_0$、$\beta \cdot q \le \alpha < \beta \cdot (q + 1) = \beta \cdot q + \beta$の選択により。 @thm:oar-division、一部の $r$ の $\alpha = \beta \cdot q + r$ のパート 1 によって。 $r \ge \beta$ の場合は、@prop:oar-add-laws のパート 3 による $\alpha \ge \beta \cdot q + \beta$。つまり$r < \beta$。
:::

::: solution exr:oar-change-of-base
1. @prop:oar-exp-laws、$2^{\omega \cdot \eta + n} = (2^\omega)^\eta \cdot 2^n = \omega^\eta \cdot 2^n$ のパート 2 と 3 による。
2. $\delta_i$ が減少すると、商 $\eta_i$ は増加しないため、等しい $\eta_i$ が隣り合います。左の分配性により、グループ $\omega^\eta \cdot 2^{n_1} + \dots + \omega^\eta \cdot 2^{n_j}$ が $\omega^\eta \cdot (2^{n_1} + \dots + 2^{n_j})$ に変わります。係数は $0$ より大きい自然数であり、異なるグループの $\eta$ は厳密に減少するため、結果は正規形になります。
3. 指数は、$\omega \cdot (\omega + 3) + 1$、$\omega \cdot \omega + 4$、$\omega \cdot 1 + 2$、$\omega \cdot 1 + 0$ のように分割されます。用語は、$\omega^{\omega + 3} \cdot 2$、$\omega^\omega \cdot 16$、$\omega \cdot 4$、および $\omega$ です。したがって、通常の形式は $\omega^{\omega + 3} \cdot 2 + \omega^\omega \cdot 16 + \omega \cdot 5$ です。
4. 2 つの正規形が異なるものとします。その場合、一方が他方の適切な初期部分であるか、またはそれらは何らかのインデックスで最初に異なります。いずれの場合も、@prop:oar-normal-compare は、一方の順序数が他方の順序数より小さいため、それらは等しくないことを示しています。
:::

::: solution exr:oar-weak-goodstein
1. $b = k + 2$ にしましょう。 $b$ を $b + 1$ に置き換えても桁は変わらないため、順序数は $\sigma = \sum_i \omega^{e_i} \cdot d_i$ のままです。 $1$ を減算すると、最後の項 $(b + 1)^{e} \cdot d$ が変更されます。 $e = 0$ の場合、数字 $d$ は 1 減り、順序数も減ります。 $e > 0$ の場合、用語は $(b + 1)^e \cdot (d - 1) + b \cdot (b + 1)^{e - 1} + \dots + b \cdot (b + 1) + b$ となり、順序数は $\omega^e \cdot (d - 1) + \omega^{e - 1} \cdot b + \dots + b < \omega^e \cdot d$ になります。どちらの場合も順序数は低下し、すべてが $\omega^\omega$ を下回ります。順序数の降順シーケンスは有限であるため、一部の $h_k$ は $0$ になります。
2. シーケンスは $4, 8, 9, 10, 11, 11, 11, 11, 11, 11, 11, 10, 9, \dots, 1, 0$ で、順序数は $\omega^2$、$\omega \cdot 2 + 2$、$\omega \cdot 2 + 1$、$\omega \cdot 2$、次に $\omega + 5$ から、ベース $11$ の $h_9 = 11$ での $\omega$、次に $11, 10, \dots, 0$ になります。ということで$h_{21} = 0$。
3. 弱いシーケンスでは、指数 $e_i$ は決して変化しないため、順序数は自然数の指数を持ち、$\omega^\omega$ よりも小さくなります。遺伝的数列では、指数もバンプされ、順番に順序数になります。数値 $2^{2^{\cdot^{\cdot^{2}}}}$ の順序数 $e_n$ など、任意の高さの塔が発生するため、$\varepsilon_0$ のすべてが必要です。
:::

::: solution exr:oar-epsilon-countable
1. 集合 $\alpha \oplus \beta$ は 2 つの可算集合の和集合であり、$\alpha \otimes \beta$ は 2 つの可算集合の積です。どちらも F1 で数えられます。
2. $F(\beta, \alpha)$ の関数は、可算集合 $\beta \times \alpha$ の有限部分集合である $(x, f(x))$ と $f(x) \ne 0$ のペアの有限集合によって与えられます。可算集合の有限部分集合は可算集合を形成します。したがって、$\alpha^\beta$ は @prop:oar-finite-support によって数えられます。
3. $e_0 = \omega$ は可算、$e_{n + 1} = \omega^{e_n}$ はパート 2 と帰納法で可算です。
4. 再帰によって $\alpha < \varepsilon_0$ の文字列 $s(\alpha)$ を定義します。 $s(0)$ はシンボル $0$ で、通常形式の $\alpha$ の場合、$s(\alpha)$ は文字列 $(s(\beta_1), c_1; \dots; s(\beta_k), c_k)$ であり、各 $c_i$ は 10 進数で表示されます。 $\beta_i < \alpha$ by @prop:oar-epsilon-zero のように、再帰は理にかなっています。 @thm:oar-cantor-normal-form の一意性と帰納法により、$s$ は単射的です。有限のアルファベット上の文字列は、長さ順にリストしてから辞書の順序でリストできるため、選択の余地なく可算セットを形成します。可算集合の可算和集合には一般に可算選択が必要なため、第 3 部だけではこれが得られません (第 7 章)。
:::

::: solution exr:oar-normal-product
1. $\beta'_i > 0$ の $\omega^{\beta_1 + \beta'_i} \cdot c'_i$ という用語には、@prop:oar-add-laws のパート 3 によって厳密に減少する指数があり、すべてが $\beta_1 = \beta_1 + 0$ を上回っています。最後の項 $\alpha \cdot c'_m$ は $\omega^{\beta_1} \cdot (c_1 c'_m) + \rho$ であり、その指数は最大 $\beta_1$ です。したがって、項は書かれているとおりの正規形であり、主要な指数は $\beta_1 + \beta'_1$ です。 $\alpha'$ が自然数の場合、これは $\beta_1 + 0$ になります。
2. 帰納法: $\alpha^{n + 1} = \alpha^n \cdot \alpha$ には主指数 $\beta_1 \cdot n + \beta_1 = \beta_1 \cdot (n + 1)$ があります。
3. $\alpha \ge \omega$の場合は$\beta_1 \ge 1$。パート2と@lem:oar-normal-bound、$\omega^{\beta_1 \cdot n} \le \alpha^n < \omega^{\beta_1 \cdot n + 1} \le \omega^{\beta_1 \cdot (n + 1)}$による。 @prop:oar-exp-laws のパート 7 と @prop:oar-mul-laws のパート 8 により、最高値 $\alpha^\omega = \sup_n \omega^{\beta_1 \cdot n} = \omega^{\beta_1 \cdot \omega}$ を取得します。つまり、$(\omega^2 + 1)^\omega = \omega^{2 \cdot \omega} = \omega^\omega$と$(\omega^\omega + \omega)^\omega = \omega^{\omega \cdot \omega} = \omega^{\omega^2}$です。
:::

::: solution exr:oar-cantor-paper
概要です。カントールは、1895 年に順序タイプに対して定義した [@cantor1897] の整数集合 [@cantor1897] の和と積を通じて、順順序数の和と積を定義しました。 @def:oar-ordered-sum のように、合計は最初のセットの後に 2 番目のセットが続きます。この論文では、私たちと同じように、左側に被乗数、右側に乗数を書いているので、$\omega \cdot 2$ は $\omega$ を 2 回とったものになります。 1883 年の彼の初期の作品では、逆の順序が使用されていました。彼のべき乗と正規形に関するセクションでは、2 番目の数クラスの数値、可算順序数を扱い、セクション 19 では、それぞれを @thm:oar-cantor-normal-form のように基数 $\omega$ で書き込みます。セクション 20 では、イプシロン数、$\omega^\xi = \xi$ の解、およびその最小値 $\varepsilon_0$ を扱います。超有限再帰 (第 4 章) がそれらすべての演算を一度に定義しているため、私たちの理論は可算順順序数だけでなくすべての順順序数をカバーしています。
:::

::: solution exr:oar-goodstein-paper
Rathjen [@rathjen2015] 以降の概要。制限順序定理は、$\varepsilon_0$ より下の厳密に降順の順順序数列が有限であることを示します。グッドスタインは、これが自然数 [@goodstein1944] に関する記述と同等であることを証明しました。つまり、遺伝表記における塩基の変更と減算によって構築される数列は、$0$ に達するということです。 @def:oar-goodstein の配列がこれに該当します。 @thm:oar-goodstein の証明は、順序数から数値への方向です。$0$ に達しないシーケンスは、$\varepsilon_0$ より下の無限降順シーケンスになります。ゲンツェンは、$\varepsilon_0$ [@gentzen1936] までの超限帰納法によってペアノ算術の一貫性を証明したため、数値のみを表すこの帰納法の形式が興味深いものでした。グッドスタインは最初にゲンツェンの定理にちなんで自分の論文にタイトルを付けました。
:::

::: solution exr:oar-kirby-paris
概要です。カービーとパリスは、「各グッドスタイン数列は 0 に達する」というステートメントはペアノ算術で述べることができますが、[@kirby1982] では証明できないことを証明しました。彼らの証明には非標準の算術モデルが使用されています。ヒドラ ゲームでは、プレイヤーは有限の木から頭を切り取り、木は切るたびに新しい頭が成長します。各ツリーは $\varepsilon_0$ より下の順序数を表し、カットごとに順序数が下がるため、各ゲームが終了します。カービーとパリスは、この事実もペアノ算術では証明できないことを示しています。 @thm:oar-goodstein と矛盾はありません。私たちの証明は ZF で機能し、$\varepsilon_0$ の順序が正しいことを証明できるため、ペアノ算術以上の証明が可能です。
:::
