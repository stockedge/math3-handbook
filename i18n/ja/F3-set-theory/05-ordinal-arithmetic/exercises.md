---
title: 演習
---

::: exercise exr:oar-compute-sums {level=1}
それぞれの順序数を計算し、カントール正規形で書きます。

1. $3 + \omega + 5$
2. $\omega + 3 + \omega^2$
3. $(\omega + 1) + (\omega + 1)$
4. $2 \cdot \omega \cdot 3$
5. $\omega \cdot 2 \cdot \omega$
6. $(\omega \cdot 2 + 1) \cdot 2$
7. $(\omega + 5) \cdot \omega$
8. $\omega \cdot (\omega + 5)$
:::

::: exercise exr:oar-normal-forms {level=1}
1. カントール正規形で書きます: $\omega \cdot 3 + \omega^2 \cdot 2 + \omega^3 + 4$; $(\omega^2 + \omega + 1) \cdot 3$; $(\omega + 2)^2$; $\omega^{1 + \omega} \cdot 2 + \omega^{\omega + 1}$。
2. $2^\omega = \omega$ を使用してカントール標準形式で記述します: $2^{\omega + 3}$ および $2^{\omega \cdot 2 + 1}$。
3. $\omega + 5$ を基本 $2$ の正規形式で記述します。
:::

::: exercise exr:oar-which-equalities {level=1}
すべての順序数 $\alpha$、$\beta$、$\gamma$ に当てはまるのはどれですか?失敗したものごとに、失敗した順順序数を与えます。

1. $\alpha + \beta = \beta + \alpha$
2. $(\alpha + \beta) \cdot \gamma = \alpha \cdot \gamma + \beta \cdot \gamma$
3. $\alpha \cdot (\beta + \gamma) = \alpha \cdot \beta + \alpha \cdot \gamma$
4. $(\alpha \cdot \beta)^\gamma = \alpha^\gamma \cdot \beta^\gamma$
5. $\alpha^{\beta + \gamma} = \alpha^\beta \cdot \alpha^\gamma$
6. $\beta + \alpha = \gamma + \alpha$の場合、$\beta = \gamma$
7. $\alpha < \beta$の場合、$\alpha + \gamma < \beta + \gamma$
8. $\alpha^2 = \alpha \cdot \alpha$
:::

::: exercise exr:oar-order-pictures {level=1}
各ウェルオーダーのオーダータイプを指定します。

1. $\mathbb{N}$ の後に $\{0, 1, 2\}$ のコピーが続きます。
2. $\{0, 1, 2\}$ の後に $\mathbb{N}$ のコピーが続きます。
3. $\mathbb{N} \times \{0, 1, 2\}$、最初の座標で順序付けされ、次に 2 番目の座標で順序付けされます。そして、同じセットが 2 番目の座標によって順序付けされ、次に最初の座標によって順序付けされます。
4. 通常の $\mathbb{Q}$ の順序で $\{m - \tfrac{1}{n} : m, n \ge 1\}$ を設定します。
5. セット $\mathbb{N}^3$ は、最初の座標、次に 2 番目、そして 3 番目の座標の順に並べられます。
6. 対称差 $(A \setminus B) \cup (B \setminus A)$ の最大要素が $B$ にある場合、$\mathbb{N}$ の有限サブセット。$A < B$ になります。
:::

::: exercise exr:oar-left-cancellation {level=2}
1. パート 3 から @prop:oar-add-laws のパート 4 を証明し、パート 4 から @prop:oar-mul-laws のパート 5 を証明します。
2. $\xi + \omega = \omega$ ではすべての順序数 $\xi$ を検索し、$\xi \cdot \omega = \omega$ ではすべての $\xi$ を検索します。
3. 右側のキャンセルは両方の操作で失敗すると結論付けます。
:::

::: exercise exr:oar-omega-plus-one-squared {level=2}
1. カントール正規形で $(\omega + 1)^2$ を計算します。これを、自然数の二項公式が与える値である $\omega^2 + \omega \cdot 2 + 1$ と比較してください。
2. それぞれの自然数 $n \ge 1$ に対して $\omega^n \le (\omega + 1)^n < \omega^{n + 1}$ であることを示し、$(\omega + 1)^\omega = \omega^\omega$ と結論付けます。
3. $(\omega + 1)^{\omega + 1}$ を計算します。
:::

::: exercise exr:oar-absorption {level=2}
1. $\alpha < \omega^\gamma \le \beta$ にしましょう。 $\alpha + \beta = \beta$ を証明してください。ヒント: $\beta = \omega^\gamma + \delta$ を @thm:oar-division と書き、@lem:oar-absorb を使用します。
2. $\alpha \cdot \omega \le \beta$ のときに $\alpha + \beta = \beta$ が正確に成り立つことを証明します。
:::

::: exercise exr:oar-two-to-omega {level=2}
1. @def:oar-exponentiation から $2^\omega = \omega$ を証明し、各自然数 $n \ge 2$ に対して $n^\omega = \omega$ を証明します。
2. $2^{\omega + 1}$、$2^{\omega \cdot 2}$、および $4^\omega$ を計算します。
3. $(2^2)^\omega$ を $2^{2 \cdot \omega}$ および $2^{\omega \cdot 2}$ と比較してください。 @prop:oar-exp-laws のパート 3 ではどれが得られますか?
:::

::: exercise exr:oar-no-right-division {level=2}
1. $\xi + \omega = \omega \cdot 2$ の解 $\xi$ が、$n \in \omega$ の順序数 $\omega + n$ であることを示します。したがって、正しい差異が存在する場合、それは一意である必要はありません。
2. $\xi \cdot \omega$ が $0$ であるか、各 $\xi$ の $\omega$ のべき乗であることを示します。 $\xi \cdot \omega = \omega \cdot 2$ には解決策がないと結論付けます。
3. $\omega = q \cdot 2 + r$ には順序数 $q$ と $r < 2$ がないことを示します。したがって、右辺の約数による除算は失敗します。
:::

::: exercise exr:oar-compute-goodstein {level=2 compute=true}
`examples/F3/cnf` パッケージまたは独自のプログラムを使用します。

1. 各項の順序数 $o_{k + 2}(g_k)$ を使用して、$2$ と $3$ のグッドスタイン数列を計算します。
2. $4$ のグッドスタイン数列の最初の 12 項と、$g_9$ および $g_{10}$ の順序数を計算します。最後の桁 $0$ はどの項ですか?
3. $5$ のシーケンスの最初の 5 項を順序数とともに計算します。
:::

::: exercise exr:oar-division-least {level=3}
この演習では、最高値の代わりに最小要素を使用して、@thm:oar-division のパート 2 の 2 番目の証明を行います。 $\beta > 0$にしましょう。

1. $\alpha < \beta \cdot (\alpha + 1)$ を表示すると、$\alpha < \beta \cdot \xi$ を含む最小の $\xi$ が存在します。 $\xi_0$と呼んでください。
2. $\xi_0$ が $0$ ではなく、制限でもないことを示します。ヒント: @prop:oar-mul-laws のパート 8 を使用します。
3. $\xi_0 = q + 1$と書きます。 $\beta \cdot q \le \alpha < \beta \cdot q + \beta$ を示し、左引き算で証明を終えます。
:::

::: exercise exr:oar-change-of-base {level=3}
1. $\alpha = 2^{\delta_1} + \dots + 2^{\delta_k}$ を、$\delta_1 > \dots > \delta_k$ を伴う $\alpha$ の基本 $2$ 正規形とします。 $\delta_i = \omega \cdot \eta_i + n_i$ と $n_i < \omega$ のように、各指数を $\omega$ で割ります。 $2^{\delta_i} = \omega^{\eta_i} \cdot 2^{n_i}$ を表示します。
2. 同じ $\eta_i$ を持つ項をグループ化し、その結果が $\alpha$ のカントール正規形であることを示します。
3. これを使用して、カントール正規形で $2^{\omega^2 + \omega \cdot 3 + 1} + 2^{\omega^2 + 4} + 2^{\omega + 2} + 2^{\omega}$ を記述します。
4. @prop:oar-normal-compare から $b = \omega$ に対する @thm:oar-cantor-normal-form の一意性部分を証明します。
:::

::: exercise exr:oar-weak-goodstein {level=3}
$n$ の *弱いグッドスタイン数列* は、基底 $b$ に指数を書かずに、通常の方法で各項を基底 $b$ に書き込みます。したがって、$h_0 = n$、およびベース $k + 2$ の $h_k = \sum_i (k + 2)^{e_i} \cdot d_i$ の場合は、$h_{k + 1} = \sum_i (k + 3)^{e_i} \cdot d_i - 1$、一方で $h_k > 0$ になります。

1. $h_k$ に順序数 $\sum_i \omega^{e_i} \cdot d_i$ を代入し、これらの順序数が厳密に減少することを示します。各弱いグッドスタイン シーケンスが $0$ に達し、順序数が $\omega^\omega$ より下であると結論付けます。
2. $4$ の弱いグッドスタイン数列を計算し、それが $h_{21}$ で $0$ に達することを示します。
3. @thm:oar-goodstein の証明には $\varepsilon_0$ までの順序数が必要であり、この証明は $\omega^\omega$ 以下のもののみが必要であることを説明してください。
:::

::: exercise exr:oar-epsilon-countable {level=3}
1. $\alpha$ と $\beta$ が可算である場合、$\alpha + \beta$ と $\alpha \cdot \beta$ は可算であることを示します。ヒント: @prop:oar-add-type と @prop:oar-mul-type。
2. $\alpha$ と $\beta$ が可算である場合、$\alpha^\beta$ も可算であることを示します。ヒント: @prop:oar-finite-support。
3. @eq:oar-epsilon-zero の各 $e_n$ は可算であると結論付けます。
4. 選択した公理を使用せずに、$\varepsilon_0$ が可算であることを証明します。$\varepsilon_0$ の下の各順序数を、そのツリーによって有限の記号列として書き込み、@thm:oar-cantor-normal-form を使用します。
:::

::: exercise exr:oar-normal-product {level=3}
$\alpha > 0$ と $\alpha' > 0$ に先行指数 $\beta_1$ と $\beta'_1$ があるものとします。

1. @sec:oar-computing の積公式の右辺が、項が吸収または結合されていないそのままのカントール正規形であること、および $\alpha \cdot \alpha'$ の主要指数が $\beta_1 + \beta'_1$ であることを示します。
2. 各自然数 $n \ge 1$ の $\alpha^n$ の主要指数は $\beta_1 \cdot n$ であると推定します。
3. $\alpha \ge \omega$のときは$\alpha^\omega = \omega^{\beta_1 \cdot \omega}$であることを証明してください。 $(\omega^2 + 1)^\omega$ と $(\omega^\omega + \omega)^\omega$ を見つけます。
:::

::: exercise exr:oar-cantor-paper {level=4 source=cantor1897}
Cantor の *Beiträge* [@cantor1897] の第 2 部のセクション 14 から 20 をドイツ語または Jourdain の英語訳で読んでください。カントールは 2 つの注文タイプの和と積をどのように定義し、乗数をどちら側に置くのでしょうか?セクション 19 の通常のフォームを @thm:oar-cantor-normal-form と比較し、セクション 20 のイプシロン数を @def:oar-epsilon-number と比較してください。彼の理論はどの数値をカバーし、私たちの理論はどの数値をカバーするのでしょうか?
:::

::: exercise exr:oar-goodstein-paper {level=4 source=goodstein1944}
Rathjen [@rathjen2015] の説明とともに、Goodstein の 1944 年 [@goodstein1944] の論文を読んでください。制限順序定理とは何ですか?グッドスタインはそれと同等であることを証明する自然数についてのどのステートメントですか? @thm:oar-goodstein の証明がこの等価性の一方向をどのように使用するかを説明してください。 1944 年にゲンツェン [@gentzen1936] の定理によって $\varepsilon_0$ 以下の順序数が注目されたのはなぜですか?
:::

::: exercise exr:oar-kirby-paris {level=4 source=kirby1982}
カービィとパリの記事 [@kirby1982] を読んでください。グッドスタイン数列に関する結果を述べ、それがどの理論に当てはまるかを述べてください。彼らのヒドラ ゲームと、その中で $\varepsilon_0$ 以下の順序数が果たす役割について説明してください。結果が @thm:oar-goodstein と矛盾しないのはなぜですか?
:::
