---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:tfr-induction
1. $W_a = \emptyset$ は最小要素の $a = 0$ のみ。最大の要素である$a = \omega$専用の$W_a = \omega$。
2. 各 $\beta < \alpha$ に $F(\beta) = \beta$ があるとします。次に$F(\alpha) = \bigcup \{\beta + 1 : \beta < \alpha\}$。 $\beta < \alpha$ を含む各 $\beta + 1$ は、$\beta \in \alpha$ および $\beta \subseteq \alpha$ のように、$\alpha$ のサブセットです。各 $\beta \in \alpha$ は $\beta + 1$ 内にあります。したがって、和集合は $\alpha$ で、@thm:tfr-induction は各 $\alpha$ に対して $F(\alpha) = \alpha$ を与えます。
3. それはセット $S = \{\beta \in \gamma + 1 : \neg \varphi(\beta)\}$ を形成します。反例は集合を形成する必要はなく、クラスには証明が集合に関する @prop:wo-sup から取得できる最小要素がありません。
:::

::: answer chk:tfr-well-founded
1. 1 つ目はそうではありません。各 $x$ には先行する $x + 1$ があるため、$\omega$ には最小限の要素がありません。 2 つ目は十分な根拠があります。$x$ の前身は $x - 1$ であり、空でないセットでは最小数が最小になります。
2. $\operatorname{rk}(0) = 0$、$\operatorname{rk}(1) = \operatorname{rk}(2) = 1$、$\operatorname{rk}(3) = 2$。
3. $\in$ の下の $x$ の前身は、$y \in x$ を備えた $y \in A$ です。 $A$ は推移的であるため、各 $y \in x$ は $A$ 内にあります。つまり$\operatorname{pred}_\in(x) = x \cap A = x$。
:::

::: answer chk:tfr-recursion
1. $F(\alpha) = \bigcup \{F(\beta) : \beta < \alpha\}$。各 $\alpha$ に対する帰納法 $F(\alpha) = \emptyset$ により、空集合の集合の和集合は空になります。
2. $F(0) = \{\operatorname{ran} \emptyset\} = \{\emptyset\}$。 $F(1) = \{\{F(0)\}\} = \{\{\{\emptyset\}\}\}$。 $F(2) = \{\{F(0), F(1)\}\} = \{\{\{\emptyset\}, \{\{\{\emptyset\}\}\}\}\}$。
3. 置換。セット $\alpha$ のクラス関数 $\beta \mapsto (\beta, G(g_\beta))$ に適用されます。近似は、順序数ごとに 1 つのメンバーを持つクラスを形成するため、@thm:wo-burali-forti ではセットとしては多すぎます。
:::

::: answer chk:tfr-three-cases
1. 投稿者：@prop:tfr-induction-three。 $F(0) = 0$。 $F(\alpha) = \alpha$の場合は$F(\alpha + 1) = \alpha + 1$。各 $\beta < \lambda$ が $F(\beta) = \beta$ の場合、@prop:wo-three-kinds のパート 2 により、$F(\lambda) = \sup_{\beta < \lambda} \beta = \lambda$ になります。
2. それぞれの自然な $n$ に対する $2 + n = n + 2$、つまり $2 + \omega = \sup_n (n + 2) = \omega$。 $\omega$の上にある$\omega + 2 = (\omega + 1) + 1$も。それらは平等ではありません。
3. $g$ のドメインは $1 = 0 + 1$ なので、$G(g) = G_1(g(0)) = G_1(5)$ になります。
:::

::: answer chk:tfr-normal
1. いいえ: $\omega$、$\sup_n (n + 2) = \omega \ne \omega + 2$。 2 番目のマップも正常ではありません。厳密には増加していますが、$f(\omega) = \omega + 1$ の間 $\sup_n f(n) = \omega$ です。
2. $f^0(1) = 1$、$f(1) = \omega + 1$、$f^2(1) = \omega \cdot 2 + 1$、$f^3(1) = \omega \cdot 3 + 1$。最高値は $\omega^2$ で、$0$ の反復の場合と同じです。
3. 最大要素を持たない順順序数の集合の最高値は集合内になく、後続 $\delta + 1$ ではありません。それ以外の場合、$\delta$ はいくつかの反復の下に位置し、その反復は $\ge \delta + 1$、つまり最高値そのものになります。反復がすべて $0$ ではないため、$0$ ではありません。
:::

::: answer chk:tfr-mostowski
1. はい: 先行セット $\emptyset$、$\{a\}$、および $\{a, b\}$ は別のものです。崩壊は$\pi(a) = 0$、$\pi(b) = 1$、$\pi(c) = 2$です。
2. $\pi(a) = \emptyset$、$\pi(b) = \{\emptyset\}$、$\pi(c) = \{\{\emptyset\}\}$、$\pi(d) = \{\emptyset\}$。 $b$ と $d$ の両方に先行セット $\{a\}$ があるため、これは単射的ではありません。
3. $\pi(x)$ の要素は、一部の $y \mathrel{R} x$ では $\pi(y)$ であり、画像には $\pi(y)$ があります。これは拡張性を使用しません。
:::

::: answer chk:tfr-lean
1. それは `∀ y, r y x → β` です。`y` と、`y` が `x` の前身である証明を受け取り、値を与える関数です。 $F \restriction \operatorname{pred}_R(x)$の略です。
2. 3 番目のケースは、制限 `o` です。最高値は、`o` より下の順序数の集合 `Set.Iio o` を超えます。
3. `f` を `a` $n$ 回適用した結果、$f^n(a)$ です。 `f a = a` の場合、すべての反復は `a` なので、`Ordinal.nfp f a = a` になります。
:::

## 演習

::: solution exr:tfr-induction-facts
1. @prop:tfr-induction-threeを使用しています。 $F(0) = \emptyset = 0$。 $F(\alpha) = \alpha$の場合は$F(\alpha + 1) = \alpha \cup \{\alpha\} = \alpha + 1$。各 $\beta < \lambda$ が $F(\beta) = \beta$ の場合、@prop:wo-three-kinds のパート 2 により、$F(\lambda) = \bigcup_{\beta < \lambda} \beta = \sup \lambda = \lambda$ になります。
2. $g(3) = 4$、$g(\omega) = \omega$、$g(\omega + 2) = g(\omega + 1) + 1 = (\omega + 1) + 1 = \omega + 2$。 $\alpha < \omega$ の場合、$\omega$ を帰納すると $g(n) = n + 1$ が得られます。 $\alpha \ge \omega$ の場合、$\varphi(\alpha)$ に「$\alpha \ge \omega$ の場合は $g(\alpha) = \alpha$」と言わせます。 $0$ では $0 < \omega$ として成立します。ルール上は$\lambda$、$g(\lambda) = \lambda$が限界です。 $\alpha + 1 \ge \omega$ では、$\alpha + 1$ は自然ではないため、順序数 $\alpha$ も $\ge \omega$ になります。つまり$g(\alpha + 1) = g(\alpha) + 1 = \alpha + 1$。
:::

::: solution exr:tfr-ranks-small
1. ランク$0$: $1$。ランク$1$: $2, 3, 5, 7, 11$。ランク$2$: $4, 6, 9, 10$。ランク$3$: $8, 12$。
2. $12, 6, 3, 1$、または $12, 4, 2, 1$、または $12, 6, 2, 1$。それぞれの長さは $3$ です。
3. 多重度付き$n$の素因数の数は$\Omega(n)$と書きます。 $n$ の固有約数 $d$ には $\Omega(d) < \Omega(n)$ があり、$n / p$ は $n$ を割る素数 $p$ ごとに $\Omega(n / p) = \Omega(n) - 1$ を持つ固有約数になります。 $R$、$\operatorname{rk}(n) = \max\{\Omega(d) + 1\} = \Omega(n)$、$n > 1$、および $\operatorname{rk}(1) = 0 = \Omega(1)$ の誘導により。
:::

::: solution exr:tfr-which-well-founded
1. 十分な根拠がありません: $\omega$ には、$m + 1 \mathrel{R} m$ と同様に最小限の要素がありません。
2. 十分な根拠がある: 空ではない有限集合の集合では、要素が最も少ない集合が最小になります。
3. 十分な根拠がありません: $\omega$ には、$x + 1 \mathrel{R} x$ と同様に最小限の要素がありません。
4. 十分な根拠がある: 空ではない整数のセットでは、絶対値が最小の要素は最小になります。
5. @prop:tfr-epsilon-well-founded によって十分に確立されています。
6. 十分な根拠がある。空ではない $X \subseteq A$ に最小要素がないとします。 $x_0 \in X$ を取得し、次に $x_1 \in X$ と $x_1 \mathrel{R} x_0$ などを実行します。これらは、各段階で有限の集合からの有限の多くの選択肢であるため、選択原則は必要ありません。つまり、$A$ の固定リスト内の最初の適切な点を選択します。 $|A| + 1$ ステップの 2 点の繰り返し、$x_i = x_j$ と $i < j$、$x_j \mathrel{R} \dots \mathrel{R} x_i$ が 1 サイクルになります。
:::

::: solution exr:tfr-which-extensional
1. はい、正常にご注文いただけます (@ex:tfr-extensional-examples)。
2. はい。以前のセットは、$\emptyset$、$\{\emptyset\}$、および $\{\{\emptyset\}\}$ です。このセットは推移的であるため、これも @ex:tfr-extensional-examples のパート 1 です。
3. はい。 $\{\emptyset\}$ の先行セットは、$\emptyset$ がセットに含まれていないため空であり、$\{\{\emptyset\}\}$ の先行セットは $\{\{\emptyset\}\}$ です。集合は推移的ではないため、外延関係は推移的集合上に存在する必要はありません。その崩壊により、$\{\emptyset\}$ が $\emptyset$ に、$\{\{\emptyset\}\}$ が $\{\emptyset\}$ に送られます。
4. いいえ: $2$ と $3$ は両方とも、先行セット $\{1\}$ を持っています。
5. はい: 先行セット $\emptyset$、$\{1\}$、$\{1, 2\}$、および $\{1, 2, 4\}$ は別のものです。
:::

::: solution exr:tfr-wf-induction-proof
$X \ne A$ と仮定します。この場合、$A \setminus X$ は $A$ の空ではないサブセットであり、$R$ 最小要素 $m$ を持ちます。各 $y \mathrel{R} m$ は最小限度により $A \setminus X$ に含まれないため、$X$ に含まれます。したがって、$\operatorname{pred}_R(m) \subseteq X$ となり、仮説では $m \in X$ となり、矛盾が生じます。

2 番目のクレームについては、$X = \{x \in A : F(x) = F'(x)\}$ とします。 $\operatorname{pred}_R(x) \subseteq X$ の場合は $F \restriction \operatorname{pred}_R(x) = F' \restriction \operatorname{pred}_R(x)$、つまり $F(x) = F'(x)$ と $x \in X$ になります。命題$X = A$による。
:::

::: solution exr:tfr-descending
1. セット $\{x_n : n \in \omega\}$ は空ではありません。その各要素 $x_n$ にはその下に要素 $x_{n+1}$ があるため、最小要素はありません。
2. $x_0 \in X$を選択します。 $x_n \in X$ が与えられた場合、それは最小ではないため、セット $\{y \in X : y \mathrel{R} x_n\}$ は空ではなく、その中で $x_{n+1}$ を選択します。この構造では、$n$ ごとに 1 つの選択が行われ、それぞれの選択は前の選択に依存します。 $\omega$ の再帰定理には、$x_n$ から $x_{n+1}$ を与える関数が必要ですが、ZF にはそれを与える関数はありません。 $A$ の空でない部分集合に対する選択関数は 1 を与え、第 7 章の従属選択の公理も同様です。
3. @exr:tfr-which-well-founded のパート 6 を参照してください。有限セットで、固定リストの最初の適切な点を取得します。 $R$ にサイクルがある場合、その点の集合には最小要素がありません。
:::

::: solution exr:tfr-iterates
1. $\alpha < \beta$ の場合は、$g(\alpha) < g(\beta)$ と $f(g(\alpha)) < f(g(\beta))$。 $\lambda$を限界とする。 $g$ は厳密に増加しているため、$\beta < \lambda$ の値 $g(\beta)$ には最大の要素はなく、したがって $g(\lambda) = \sup_{\beta < \lambda} g(\beta)$ が制限となります。続いて$f(g(\lambda)) = \sup_{\gamma < g(\lambda)} f(\gamma)$。各 $\gamma < g(\lambda)$ は $g(\beta)$ の下にあるため、$f(\gamma) < f(g(\beta))$ になります。したがって、$f(g(\lambda)) = \sup_{\beta < \lambda} f(g(\beta))$。
2. $f(\alpha) > \alpha$と$f$が増えているので、$n$の誘導で$f^{n+1}(\alpha) > f^n(\alpha)$。厳密に増加する数列には最大項がないため、その最高値は項ではありません。 @chk:tfr-normal のパート 3 と同様に、これは制限です。
3. $1$、$\omega + 1$、$\omega \cdot 2 + 1$、$\omega \cdot 3 + 1$。各 $\omega \cdot k + 1$ は $\omega \cdot k$ と $\omega \cdot (k + 1)$ の間にあるため、最高値は $\omega^2 = \sup_n f^n(0)$ になります。
4. $h^n(0) = n$ なので、最高値は $\omega$ です。しかし、$h(\omega) = \omega + 1 \ne \omega$。マップ $h$ は、@ex:tfr-normal-examples のように連続していません。
:::

::: solution exr:tfr-hf-ranks
1. 推移集合 $T$ では、$x$ の前身は $x$ (@chk:tfr-well-founded) の要素です。したがって、再帰 $\operatorname{rk}(x) = \max\{\operatorname{rk}(y) + 1 : y \in x\}$ は、$x$ とその要素の要素のみを使用します。 $\in$ の帰納法により、値は各 $T$ で同じになります。
2. $0$、$1$、$2$、$2$、$3$。
3. 帰納法: $\operatorname{rk}(0) = 0$、および $\operatorname{rk}(n + 1) = \max\{\operatorname{rk}(k) + 1 : k \le n\} = n + 1$。
4. $n$ の帰納法により、$\operatorname{rk}(x) \le n$ のときに $x \in H_{n+1}$ が正確に表示されます。 $n = 0$、$H_1 = \{\emptyset\}$、$\emptyset$の場合、ランク$0$のセットのみとなります。このステップでは、$x \in H_{n+2}$ は $x \subseteq H_{n+1}$ を意味します。つまり、$x$ の各要素のランクは最大 $n$、つまり $\operatorname{rk}(x) \le n + 1$ です。したがって、$x$ は、$x \in H_{n+1}$ および $x \notin H_n$ と正確に $n$ をランク付けします。
:::

::: solution exr:tfr-which-normal
1. 正常ではありません。厳密には増加していますが、$f(\omega) = \omega + 2$ および $\sup_n f(n) = \omega$ です。
2. 通常: @prop:tfr-recursion-unique による @ex:tfr-ordinal-sum の $\alpha \mapsto 5 + \alpha$ です。
3. 正常ではありません。厳密に増加していますが、各限界で $f(\lambda)$ は以前の値の上限より 1 つ大きくなります。
4. 通常: @chk:tfr-induction と同様に、$\alpha$ ごとに $f(\alpha) = \sup\{\beta + 1 : \beta < \alpha\} = \alpha$ となるため、$f$ が ID になります。
:::

::: solution exr:tfr-recursion-proof
1. $g$ と $h$ をドメイン $D$ と $E$ での近似値とします。セットの$D \cap E$は下閉となります。 @prop:tfr-well-founded-induction を、十分に根拠のある $D \cap E$ 上の関係 $R$ と、$x$ と $g(x) = h(x)$ のセットに適用します。 $g$ と $h$ が $\operatorname{pred}_R(x) \subseteq D \cap E$ に同意する場合は、$g(x) = G(x, g \restriction \operatorname{pred}_R(x)) = G(x, h \restriction \operatorname{pred}_R(x)) = h(x)$ になります。
2. 下向きに閉じられ、$x$ を含む $A$ のすべてのサブセットの交差部分は、下向きに閉じられ、$x$ を含みます。 $\downarrow x$ と呼んでください。 $y \mathrel{R} x$用のセット$\downarrow y$と一緒に$\{x\}$です。 $X$ を、領域 $\downarrow x$ との近似を持つ $x \in A$ のセットとする。 $\operatorname{pred}_R(x) \subseteq X$ と仮定します。各 $y \mathrel{R} x$ について、$g_y$ を $\downarrow y$ の近似とし、パート 1 によって一意になります。置き換えることにより、セット $\{g_y : y \mathrel{R} x\}$ が存在します。その共用体 $h$ は、下向きに閉じられたドメイン $\bigcup_{y \mathrel{R} x} \downarrow y$ を持つパート 1 による関数です。したがって、$g = h \cup \{(x, G(x, h \restriction \operatorname{pred}_R(x)))\}$ は $\downarrow x$ の近似値となります。つまり、$x \in X$、および$X = A$です。
3. $\downarrow x$ 上の近似 $g_x$ を $x \in A$ に置き換えることにより、セットが形成されます。それらの結合 $F$ は、ドメイン $A$ を持つパート 1 による関数です。各 $x$ について、$F$ は、$\operatorname{pred}_R(x)$ を含む $\downarrow x$ 上の $g_x$ と一致するため、$F(x) = G(x, F \restriction \operatorname{pred}_R(x))$ になります。一意性は@exr:tfr-wf-induction-proofです。
4. パート 2 では、近似値 $g_y$ のセットを形成し、パート 3 では、$g_x$ のセットを形成します。各ステップでは、クラス関数 $y \mapsto g_y$ をセットに適用します。
:::

::: solution exr:tfr-fixed-point-proof
1. ある $n$ に対して $f^{n+1}(\alpha) = f^n(\alpha)$ の場合、後のすべての反復は $f^n(\alpha)$ に等しいため、$\beta = f^n(\alpha)$ となり、これは固定小数点になります。そうでない場合、反復回数は厳密に増加し、$\beta$ が制限 (@exr:tfr-iterates) となります。それぞれの $\gamma < \beta$ には $n$ の $\gamma < f^n(\alpha)$ があるため、$f(\gamma) < f^{n+1}(\alpha) \le \beta$ になります。各 $f^{n+1}(\alpha) = f(f^n(\alpha))$ は、$\beta$ より下の点の値です。したがって、$\sup_{\gamma < \beta} f(\gamma) = \sup_n f^{n+1}(\alpha) = \beta$、連続性により $f(\beta) = \beta$ となります。
2. $\alpha = f^0(\alpha) \le \beta$。 $\delta \ge \alpha$ を固定点とします。 $n$、$f^n(\alpha) \le \delta$ の帰納法により、$f^n(\alpha) \le \delta$ の場合は、$f$ が増加するため、$f^{n+1}(\alpha) \le f(\delta) = \delta$ になります。つまり$\beta \le \delta$。
3. $S$ に最大の要素がある場合、$\sup S$ はその要素、つまり固定点です。そうでない場合は、$\mu = \sup S$ が制限となり、$f(\mu) = \sup_{\gamma < \mu} f(\gamma)$ になります。各 $\gamma < \mu$ はいくつかの $\delta \in S$ の下にあるため、$f(\gamma) < f(\delta) = \delta \le \mu$ になります。つまり、$f(\mu) \le \mu$、$f(\mu) \ge \mu$ by @ex:tfr-increasing。
4. $g$ を 3 つのケースで定義します。 $g(0)$ は最小の不動点、$\sup_n f^n(0)$ です。 $g(\alpha + 1)$ は、$g(\alpha)$ より上の最小の不動点、つまり $\sup_n f^n(g(\alpha) + 1)$ です。および $g(\lambda) = \sup_{\beta < \lambda} g(\beta)$、パート 3 による固定点。その場合、$g$ は正常です。帰納法により、$g(\alpha)$ は $\alpha$ 番目の固定点です。各固定点は、いくつかの $\alpha$ の $g(\alpha)$、つまり、その固定点の $g(\alpha) \ge$ を持つ最小の $\alpha$ です。
:::

::: solution exr:tfr-mostowski-proof
1. $X$ を $x \in A$ のセットとし、$\pi(x) = \pi(y)$ が各 $y \in A$ の $x = y$ を意味するようにします。 $\operatorname{pred}_R(x) \subseteq X$ と仮定し、$\pi(x) = \pi(y)$ とします。 $z \mathrel{R} x$ の場合は $\pi(z) \in \pi(x) = \pi(y)$、つまり $w \mathrel{R} y$ の場合は $\pi(z) = \pi(w)$ になります。 $z \in X$、$z = w$、つまり$z \mathrel{R} y$。逆に、$w \mathrel{R} y$ の場合は $\pi(w) \in \pi(x)$、つまり $z \mathrel{R} x$ の場合は $\pi(w) = \pi(z)$、$z \in X$ の場合は $z = w$ になります。したがって、$x$ と $y$ は同じ前身であり、$x = y$ は $R$ として拡張されたものです。したがって、$x \in X$、および $X = A$。
2. $\pi(y) \in \pi(x)$ の場合、一部の $z \mathrel{R} x$ については $\pi(y) = \pi(z)$。パート 1 では、$y = z$、したがって $y \mathrel{R} x$。
3. $x \in A$ にしましょう。 $T'$ は推移的であるため、$\sigma(x)$ の各要素は $T'$ 内にあり、一部の $y$ については $\sigma(y)$、その後 $y \mathrel{R} x$ になります。逆に、$y \mathrel{R} x$ は $\sigma(y) \in \sigma(x)$ を与えます。つまり$\sigma(x) = \{\sigma(y) : y \mathrel{R} x\}$。これは、$\pi$ を定義する再帰です。つまり、@thm:tfr-recursion-wf および $T' = \sigma[A] = \pi[A] = T$ の一意性による $\sigma = \pi$ です。
:::

::: solution exr:tfr-collapse-omega
1. $n$ごとに$\pi(n) = n$、画像は$\omega$です。誘導による: $\pi(n) = \{\pi(m) : m < n\} = \{m : m < n\} = n$。
2. パート 1 と同様に帰納法により、$n \ge 1$ に対して $\pi(n) = n - 1$。次に $\pi(0) = \{\pi(n) : n \ge 1\} = \omega$。画像は$\omega \cup \{\omega\} = \omega + 1$です。
3. パート 1 による $\pi(0, k) = k$。次に、$\pi(1, 0) = \{\pi(0, k) : k \in \omega\} = \omega$、$n$ の誘導による $\pi(1, n) = \omega + n$、つまり $\pi(1, 3) = \omega + 3$。最後に、$\pi(2, 0) = \omega \cup \{\omega + n : n \in \omega\} = \omega \cdot 2$、$\omega$ を超える最小制限です。
:::

::: solution exr:tfr-hartogs
1. $Y \subseteq X$ 上の適切な順序の $<$ は、$Y \times Y \subseteq X \times X$ のサブセットです。したがって、$(Y, <) \in \mathcal{P}(X) \times \mathcal{P}(X \times X)$ と、「$<$ は $Y$ で順序が正しい」という式で分離すると、$W(X)$ が得られます。
2. $(Y, <)$の注文タイプは、$(Y, <)$から@thm:tfr-mostowskiを数式で定義した崩壊のイメージです。したがって、これは $W(X)$ のクラス関数であり、置換するとその値のセット $h(X)$ が得られます。
3. $(Y, <) \in W(X)$ の順序タイプが $\alpha$ の場合、崩壊の逆は、$\alpha$ から $Y$ への全単射、つまり射出 $\alpha \to X$ です。逆に、注入 $f : \alpha \to X$ は、次数 $\alpha$ を、次数タイプ $\alpha$ の画像の適切な次数に運びます。 $\beta < \alpha$ と $\alpha \in h(X)$ の場合、$f \restriction \beta$ は $\beta \in h(X)$ を示します。したがって、$h(X)$ は順序数の推移的なセットであり、@prop:wo-sup による順序数です。射出 $h(X) \to X$ があった場合、$h(X) \in h(X)$ になりますが、どの順序数も満たされません。
4. $X$をセットとします。インジェクション $h(X) \to X$ は存在しないため、仮説によれば、インジェクション $f : X \to h(X)$ が存在します。この場合、$f[X]$ は順序数のセットであるため、$x \prec y \iff f(x) < f(y)$ は $X$ に対して適切な順序になります。
5. ハートグスは、公理を選択せずにツェルメロの公理システムを使用しました。各セットに対して、彼は注入的にマッピングできない整然としたセットを与えました。したがって、任意の 2 つの集合の比較可能性は、整序定理を意味し、それとともに選択公理も意味します。金森 [@kanamori2012] は、ヘッセンベルクが、1915 年にはまだ定義されていなかったフォン・ノイマンの順序数を回避する、最終セグメントのシステムを通じて適切な順序をレンダリングする方法を彼に教えたと報告しています。第 6 章では、$h(X)$ を使用して初期順序数を構築しています。
:::

::: solution exr:tfr-cantor-derived
1. $P' = \{0\}$。$0$ の周囲の各間隔には点 $1/n$ が含まれており、各 $1/n$ の周囲には $P$ の他の点を持たない間隔があるためです。 $P'' = \emptyset$ は、単一ポイントとして制限ポイントがありません。 2 番目のセットでは、$m$ および $n$ が境界を持つ一連の点 $1/m + 1/n$ は、有限の多くの値を取ります。それ以外の場合、$m$ と $n$ のいずれかがサブシーケンスに沿って成長し、制限は $1/k$ または $0$ になります。各 $1/k = 1/(2k) + 1/(2k)$ は $P$ 内にあるため、$P$ は閉じられ、$P' = \{0\} \cup \{1/k : k \ge 1\}$ になります。次に$P'' = \{0\}$と$P''' = \emptyset$。
2. 派生セットは常に閉じており、閉じたセットの共通部分は閉じられます。したがって、各 $P^{(\alpha)}$ は帰納法によって閉じられます。閉集合 $Q$ の派生集合は $Q$ の部分集合であるため、$P^{(\alpha + 1)} \subseteq P^{(\alpha)}$ になります。 $\beta$、$\alpha \le \beta$ の $P^{(\beta)} \subseteq P^{(\alpha)}$ に対する帰納法により、後続のステップでは最後のコメントが使用され、極限 $\beta$ での集合 $P^{(\beta)}$ は、項の中に $P^{(\alpha)}$ を含む交差になります。
3. $\beta \ge \alpha$ の誘導により。 $P^{(\beta)} = P^{(\alpha)}$の場合は$P^{(\beta + 1)} = (P^{(\alpha)})' = P^{(\alpha)}$。極限 $\lambda > \alpha$ では、$P^{(\beta)}$ と $\alpha \le \beta < \lambda$ のセットはすべて $P^{(\alpha)}$ に等しく、以前のセットにはパート 2 にそれが含まれています。したがって、交差は $P^{(\alpha)}$ です。
4. 有理端を持つ開区間のリスト $I_0, I_1, \dots$ を修正します。 $P^{(\alpha + 1)} \ne P^{(\alpha)}$にしましょう。 $P^{(\alpha + 1)} \subseteq P^{(\alpha)}$ と同様に、集合 $P^{(\alpha)}$ はその限界点ではない点 $x$ を持ち、一部の $I_k$ はちょうど $\{x\}$ で $P^{(\alpha)}$ と一致します。 $\alpha$ をそのような最も少ない $k$ に送信します。 $\alpha < \beta$ が両方とも同じ $k$ に行く場合は、$I_k \cap P^{(\beta)} \subseteq I_k \cap P^{(\alpha)} = \{x\}$、したがって $x \in P^{(\beta)} \subseteq P^{(\alpha + 1)}$ となり、矛盾します。したがって、$\alpha$ と $P^{(\alpha + 1)} \ne P^{(\alpha)}$ は可算セットを形成します。パート 3 では、順順序数の最初のセグメント、可算順順序数 $\alpha^*$ および $P^{(\alpha^* + 1)} = P^{(\alpha^*)}$ を形成します。
5. カントールは 1872 年に三角関数系列 [@cantor1872] に関する論文で派生集合 $P^{(n)}$ を定義しました。それらをすべて超えるには、自然数を超えるインデックスが必要でした。そして彼のシリーズ [@cantor1883] の第 5 部では超有限数を紹介しました。同じ論文では、完全集合に $P' = P$ の名前を付け、閉集合は完全集合と可算集合の和集合であるという定理の最初の形式を述べています。パート 4 はその定理の核心です。$P^{(\alpha^*)}$ は完全であり、途中で削除された点は可算集合を形成します。
:::

::: solution exr:tfr-collapse-compute
1. ランクは$a: 0$、$b: 1$、$c: 2$、$d: 2$、$e: 3$、$f: 4$です。先行セット $\emptyset$、$\{a\}$、$\{b\}$、$\{a, b\}$、$\{a, c\}$、および $\{d, e\}$ は別個であるため、$R$ は拡張的です。
2. コード $0$ の $\pi(a) = \emptyset$;コード $1$ の $\pi(b) = \{\emptyset\}$;コード $2$ の $\pi(c) = \{\{\emptyset\}\}$;コード$3$の$\pi(d) = \{\emptyset, \{\emptyset\}\}$;コード$2^0 + 2^2 = 5$の$\pi(e) = \{\emptyset, \{\{\emptyset\}\}\}$;コード$2^3 + 2^5 = 40$の$\pi(f) = \{\pi(d), \pi(e)\}$。
3. いいえ: $g$ には、$b$ と同じ、先行セット $\{a\}$ があります。ポイント $g$ はコード $1$、つまり $b$ のコードを取得するため、崩壊は単射的ではありません。
:::
