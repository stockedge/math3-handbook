---
title: 演習
---

::: exercise exr:tfr-induction-facts {level=1}
@prop:tfr-induction-three の 3 つのケースを使用して、超限帰納法によって各ステートメントを証明します。

1. 制限値 $\lambda$ を $F(0) = \emptyset$、$F(\alpha + 1) = F(\alpha) \cup \{F(\alpha)\}$、$F(\lambda) = \bigcup_{\beta < \lambda} F(\beta)$ とします。次に、$\alpha$ ごとに $F(\alpha) = \alpha$ になります。
2. 制限値 $\lambda$ を $g(0) = 1$、$g(\alpha + 1) = g(\alpha) + 1$、$g(\lambda) = \lambda$ とします。 $g(3)$、$g(\omega)$、および $g(\omega + 2)$ を計算します。次に、各 $\alpha < \omega$ の $g(\alpha) = \alpha + 1$ と、各 $\alpha \ge \omega$ の $g(\alpha) = \alpha$ を示します。
:::

::: exercise exr:tfr-ranks-small {level=1}
集合 $A = \{1, 2, \dots, 12\}$ では、$y$ が $x$ と $y \ne x$ を割ったとき、$y \mathrel{R} x$ とします。

1. $A$ の各要素のランクを @sec:tfr-well-founded のルールで計算します。
2. $12$ からの最長の下降チェーンを与えます。
3. $n$ の順位が、多重度で数えた $n$ の素因数の数であることを示します。
:::

::: exercise exr:tfr-which-well-founded {level=1}
これらの関係のうち、十分に根拠のあるものはどれですか?そうでないものごとに、最小要素のない空でないセットを与えます。

1. $y \mathrel{R} x \iff y > x$、$\omega$上。
2. $y \mathrel{R} x \iff y \subsetneq x$、$\omega$ の有限サブセットのセット上。
3. $y \mathrel{R} x \iff y = x + 1$、$\omega$上。
4. $y \mathrel{R} x \iff |y| < |x|$ は整数のセットで、$|y|$ は絶対値です。
5. どのセットでも $\in$。
6. 循環のない有限関係 $x_0 \mathrel{R} x_1 \mathrel{R} \dots \mathrel{R} x_k \mathrel{R} x_0$ と $k \ge 0$。あなたの答えを証明してください。
:::

::: exercise exr:tfr-which-extensional {level=1}
これらの関係のうち、拡張的な関係 (@def:tfr-extensional) はどれですか?

1. $\omega$の$<$。
2. $\{\emptyset, \{\emptyset\}, \{\{\emptyset\}\}\}$ セットの $\in$。
3. $\{\{\emptyset\}, \{\{\emptyset\}\}\}$ セットの $\in$。
4. $\{1, 2, 3, 6\}$ の適切な割り算。
5. $\{1, 2, 4, 8\}$ の適切な割り算。
:::

::: exercise exr:tfr-wf-induction-proof {level=2}
@prop:tfr-well-founded-inductionを証明してください。次に、それを使用して証明します。$R$ が $A$ で十分に根拠があり、$F$ と $F'$ が、$x$ ごとに $F(x) = G(x, F \restriction \operatorname{pred}_R(x))$ と $F'(x) = G(x, F' \restriction \operatorname{pred}_R(x))$ を備えた $A$ 上の関数である場合は、$F = F'$ になります。
:::

::: exercise exr:tfr-descending {level=2}
$R$ を集合 $A$ 上のリレーションとする。

1. $R$ が十分に根拠がある場合、各 $n$ の $x_{n+1} \mathrel{R} x_n$ を含む $A$ にはシーケンス $(x_n)_{n \in \omega}$ が存在しないことを証明します。
2. $R$ が十分に根拠されていないと仮定し、$X$ を最小要素のない $A$ の空でないサブセットとする。パート 1 と同様にシーケンスを構築し、$x_0$ を選択してから、$x_n$ から各 $x_{n+1}$ を選択します。建設がどのような選択をするかを述べてください。第 7 章では、それらを可能にする原理、つまり依存選択の公理を挙げています。
3. 有限集合 $A$ には選択原理が必要ないことを示します。$R$ は、循環がない場合に正確に根拠があります。
:::

::: exercise exr:tfr-iterates {level=2}
$f$ と $g$ を通常の関数とします。

1. $f \circ g$ が正常であることを証明します。
2. $f(\alpha) > \alpha$ の場合、反復 $f^n(\alpha)$ は厳密に増加するため、その上限は極限順順序数であることを証明します。
3. $f(\alpha) = \omega + \alpha$ の場合、$n \le 3$ の反復 $f^n(1)$ とその上限を計算します。 $\sup_n f^n(0)$と比較してください。
4. $h(\alpha) = \alpha + 1$ の場合、$\sup_n h^n(0)$ を計算します。 $h$の固定点でしょうか？ @thm:tfr-fixed-point のどの仮説が失敗しますか?
:::

::: exercise exr:tfr-hf-ranks {level=2}
各セットのメンバーシップには十分な根拠があるため、推移的な有限セット $T$ の各要素は $(T, \in)$ にランクを持ちます。

1. $x$ のランクが、$x$ を含む推移集合 $T$ に依存しないことを示します。
2. $\emptyset$、$\{\emptyset\}$、$\{\{\emptyset\}\}$、$\{\emptyset, \{\emptyset\}\}$、および $\{\{\{\emptyset\}\}\}$ のランクを計算します。
3. 自然数$n$の位数が$n$であることを証明してください。
4. 遺伝的に有限な集合が、@sec:zfc-hereditarily-finite の集合 $H_n$ で、$H_{n+1}$ にあり、$H_n$ にないとき、正確にランク $n$ を持つことを証明します。
:::

::: exercise exr:tfr-which-normal {level=2}
次のクラス関数のうち、正常なものはどれですか?そうでないものごとに、@def:tfr-normal のどの条件が失敗するかを言います。

1. $f(\alpha) = \alpha + 2$。
2. $f(0) = 5$、$f(\alpha + 1) = f(\alpha) + 1$、$f(\lambda) = \sup_{\beta < \lambda} f(\beta)$。
3. $f(0) = 0$、$f(\alpha + 1) = f(\alpha) + 2$、$f(\lambda) = \sup_{\beta < \lambda} f(\beta) + 1$。
4. $f(\alpha) = \sup \{\beta + 1 : \beta < \alpha\}$。
:::

::: exercise exr:tfr-recursion-proof {level=3}
@thm:tfr-recursion-wfを証明してください。 $y \mathrel{R} x$ および $x \in D$ が $y \in D$ を暗示する場合、下向きに閉じた集合 $D \subseteq A$ を呼び出します。関数 $g$ を、その定義域が下向きに閉じられたセット $D$ および各 $x \in D$ の $g(x) = G(x, g \restriction \operatorname{pred}_R(x))$ である場合、近似値を呼び出します。

1. 2 つの近似がそれらの領域の交差部分で一致することを証明します。
2. $x \in A$ の場合、$\downarrow x$ を $x$ を含む下向きに閉じた最小のセットとします。それが存在することを示し、@prop:tfr-well-founded-induction によって、各 $x$ が領域 $\downarrow x$ との近似を持つことを証明します。
3. これらの近似の和集合が定理の関数 $F$ であり、それが一意であることを示します。
4. 証明で置換が使用されている場所を言ってください。
:::

::: exercise exr:tfr-fixed-point-proof {level=3}
@thm:tfr-fixed-pointを証明してください。 $f$ を通常とし、$\beta = \sup_n f^n(\alpha)$ とします。

1. テキストの 2 つのケースで、$f(\beta) = \beta$ であることを証明します。反復は固定点で停止するか、厳密に増加します。
2. $\alpha \le \beta$ であること、および各固定小数点 $\delta \ge \alpha$ が各 $n$ に対して $f^n(\alpha) \le \delta$ を持つことを証明します。 $\beta$ が最小不動点 $\ge \alpha$ であると結論付けます。
3. $S$ を空でない固定小数点のセットとする。 $\sup S$ が固定点であることを証明します。 $S$ が最大の要素を持つ場合を個別に扱います。
4. 値が $f$ の固定小数点を昇順に持つ正規関数 $g$ が存在することを証明します。
:::

::: exercise exr:tfr-mostowski-proof {level=3}
@thm:tfr-mostowski の証明を完了してください。 $R$ が十分に根拠があり、$A$ に拡張されたものであるとします。また、$\pi$ と $T$ が証明のとおりであるとします。

1. $\pi$ が単射であることを証明します。 $\pi(x) = \pi(y)$ が各 $y \in A$ の $x = y$ を暗黙的に示すように、$x$ のセットで @prop:tfr-well-founded-induction を使用します。
2. $\pi(y) \in \pi(x)$ が $y \mathrel{R} x$ を意味することを証明します。
3. $T'$ を推移集合とし、$\sigma : A \to T'$ を $y \mathrel{R} x \iff \sigma(y) \in \sigma(x)$ による全単射とします。それぞれの $x$ について $\sigma(x) = \{\sigma(y) : y \mathrel{R} x\}$ であることを証明します。 $\sigma = \pi$ と $T' = T$ と結論付けます。
:::

::: exercise exr:tfr-collapse-omega {level=3}
1. $(\omega, <)$ のモストウスキー崩壊を計算します。帰納法によって答えを証明してください。
2. $\omega$ では、$\prec$ を $1 \prec 2 \prec 3 \prec \dots \prec 0$ の順序とします。これは、正の整数の通常の順序で、すべての後に $0$ が続きます。 $(\omega, \prec)$ の崩壊とその画像を計算します。
3. $\omega \times \omega$ に辞書編集上の順序を持たせます。点 $(1, 0)$、点 $(1, 3)$、および点 $(2, 0)$ の崩壊を計算します。
:::

::: exercise exr:tfr-hartogs {level=4 source=hartogs1915}
この演習では、選択公理を使用せずにハートグスの定理を証明します。 $X$をセットとします。

1. $(Y, <)$ と $Y \subseteq X$ および $<$ のペアが、$Y$ 上で順序よく並んでいて、$\mathcal{P}(X) \times \mathcal{P}(X \times X)$ から分離して、集合 $W(X)$ を形成していることを示します。
2. $W(X)$ の各ペアをその注文タイプ、モストウスキー崩壊のイメージ (@ex:tfr-collapse-well-order) に送信します。注文タイプがセット $h(X)$ を形成することを置換によって示します。
3. $h(X)$ が順順序数 $\alpha$ のセットであり、これに対して注入 $\alpha \to X$ が存在すること、$h(X)$ が順順序数であること、および注入 $h(X) \to X$ が存在しないことを示します。
4. 任意の 2 つのセット $A$ および $B$ に対して、注入 $A \to B$ または注入 $B \to A$ があるとします。各セットを適切に順序付けできることを証明します。
5. ノートにある 1915 年のハートグスの論文の要約を読んでください。彼はどの公理系で作業を行い、その結果は集合の比較可能性と選択した公理について何を示したのでしょうか?
:::

::: exercise exr:tfr-cantor-derived {level=4 source=cantor1883}
実数の閉集合 $P$ の場合、その導出集合 $P'$ はその極限点の集合です。これらは、$x$ の周りの各開いた区間に $x$ 以外の $P$ の点が含まれるような $x$ です。制限 $\lambda$ に対して $P^{(0)} = P$、$P^{(\alpha + 1)} = (P^{(\alpha)})'$、および $P^{(\lambda)} = \bigcap_{\beta < \lambda} P^{(\beta)}$ を定義します。

1. $P = \{0\} \cup \{1/n : n \ge 1\}$ の $P'$ と $P''$ を計算します。 $P = \{0\} \cup \{1/m + 1/n : m, n \ge 1\}$ が閉じていることを示し、$P'$、$P''$、および $P'''$ を計算します。
2. 各 $P^{(\alpha)}$ が閉じていること、および $\alpha \le \beta$ の $P^{(\beta)} \subseteq P^{(\alpha)}$ が閉じていることを証明します。
3. $P^{(\alpha + 1)} = P^{(\alpha)}$ の場合、各 $\beta \ge \alpha$ に対して $P^{(\beta)} = P^{(\alpha)}$ であることを証明します。
4. $P^{(\alpha + 1)} = P^{(\alpha)}$ を持つ可算順序数 $\alpha$ が存在することを証明します。 $P^{(\alpha + 1)} \ne P^{(\alpha)}$ を持つ各 $\alpha$ を、ちょうど 1 点で $P^{(\alpha)}$ を満たす有理端を持つ区間に送信し、マップが単射的であることを示します。
5. 点集合に関するカントールの論文のメモを読んでください。カントールは導出集合のインデックスにどの数値を使用しましたか?また、反復により閉集合に関するどの定理が導き出されましたか?
:::

::: exercise exr:tfr-collapse-compute {level=2 compute=true}
$A = \{a, b, c, d, e, f\}$ では、$R$ にペアを持たせます
$$ a \mathrel{R} b , \quad b \mathrel{R} c , \quad a \mathrel{R} d , \quad b \mathrel{R} d , \quad a \mathrel{R} e , \quad c \mathrel{R} e , \quad d \mathrel{R} f , \quad e \mathrel{R} f . $$

1. @alg:tfr-rank でランクを計算し、$R$ が外延的であることを確認します。
2. 各点の崩壊 $\pi(x)$ をセットとして計算し、そのアッカーマン コードを @alg:tfr-collapse で計算します。
3. $a \mathrel{R} g$ でポイント $g$ を追加します。その関係はまだ拡張的なものですか？ $g$ はどのコードを取得しますか?
:::
