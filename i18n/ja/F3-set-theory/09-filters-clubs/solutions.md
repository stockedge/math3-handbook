---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:club-filters
1. (a) フィルタ：$\langle \{0, 1\} \rangle$です。 (b) フィルターではありません。偶数と奇数は無限であり、それらの交差は空です。 (c) フィルター: $\langle E \rangle$ です。$E$ は偶数のセットです。 (d) フィルタ。$A$ と $E \setminus A$ を有限に設定します。プロパティ 4 は、$E \setminus (A \cap B) = (E \setminus A) \cup (E \setminus B)$ 以降維持されます。これは非プリンシパルです。$A$ とそれに等しい $\langle A \rangle$ は、$e \in E$ の各 $\omega \setminus \{e\}$ に存在するため、$E \setminus A = E$ は無限になります。
2. 2 つのセットの交差部分は $\{b\}$ であるため、フィルターは $\langle \{b\} \rangle = \{\{b\}, \{a, b\}, \{b, c\}, \{a, b, c\}\}$ になります。
3. 補数が可算である $A \subseteq \omega_1$ をセットします。
:::

::: answer chk:club-ultrafilters
1. 同様に$\langle \{a\} \rangle = \{\{a\}, \{a, b\}, \{a, c\}, \{a, b, c\}\}$、$\langle \{b\} \rangle$、$\langle \{c\} \rangle$の3つがあります。
2. (a) と (b) は $U$ 内になければなりません。これらは有限であり、$U$ には有限セットが含まれません。 (c) と (d) はそうである必要はありません。素数と他の数値は両方とも無限であるため、非主限外フィルターには素数が含まれ、別の限外フィルターには他の数値が含まれます。
3. 偶数と奇数の和集合は $\omega$ で、これはフレシェ フィルターに含まれます。どちらの集合も有限ではありません。
:::

::: answer chk:club-ultrafilter-uses
1. 最初の制限は $0$ で、通常の制限です。 2 番目は $1$ です。$\varepsilon > 0$ の場合、$n$ と $|x_n - 1| < \varepsilon$ のセットには大きな偶数がすべて含まれるため、$U$ のセットが含まれます。 3 番目のシーケンスでは、偶数の $n$ は、$4 \mid n$ の場合は $1$、$n \equiv 2 \pmod 4$ の場合は $-1$ になります。したがって、$U$ に $4$ の倍数が含まれるかどうかが制限されるため、制限は $1$ または $-1$ となり、与えられた事実によってこれが決定されるわけではありません。
2. 偶数は、同種の色の $0$ セットを形成します。同種の色のセット $1$ には、最大 2 つの要素が含まれます。3 つの数値のうち、2 つは同じパリティを持ち、それらの合計は偶数です。
3. $n$ と $n > r$ のセットは有限であるため、実際の $r$ ごとに $[n \mapsto n] > [r]$。クラスは無限に大きくなります。
:::

::: answer chk:club-clubs
1. (a) クラブ: 可算極限順序数を合わせて $0$ となります。 (b) クラブではありません。これは一連の後継順序数であるため、閉じられていません。 (c) 棍棒：尻尾。 (d) クラブ: これらは、ノーマル マップ $\alpha \mapsto \omega^2 \cdot (1 + \alpha)$ の範囲である $\omega^2$ のゼロ以外の倍数です。
2. その最高値は可算順序数の可算和集合であるため、@prop:cho-countable-union によって可算可能であり、$\omega_1$ より下になります。
3. 規則性により、$\lambda < \kappa$ 順序数の上限である $\beta_{n+1}$ が $\kappa$ を下回ります。条件 $\operatorname{cf} \kappa > \omega$ は、$\alpha = \sup_n \beta_n$ を $\kappa$ 未満に保ちます。
:::

::: answer chk:club-stationary
1. 点 $\xi$ は、各 $\alpha < \xi$ の $\xi > \alpha + 1$ の対角交点にあります。これは、$\xi = 0$ と極限順順序数に当てはまります。 $\xi = \beta + 1$ では失敗しますが、$\alpha = \beta$ では失敗します。したがって、答えは $\{0\}$ と極限順序数です。
2. いいえ、可算極限順序数のクラブとは切り離されています。
3. 可算集合 $A$ は、いくつかの $\beta < \omega_1$ によって制限されます。 $\beta$ の上のテール $C$ はクラブなので、$S \cap C$ は固定で、$S \cap C \subseteq S \setminus A$ です。
:::

::: answer chk:club-fodor
1. はい、各 $\alpha > 0$ の $0 < \alpha$ 以降。値 $0$ は引数としてゼロ以外の可算順順序数をすべて持ち、それらはクラブ、つまり定常セットを形成します。
2. $\omega \cdot 5 = \omega \cdot 4 + \omega$、つまり$f(\omega \cdot 5) = 4$。次は$\omega^2 + \omega = \omega \cdot \omega + \omega$なので$f(\omega^2 + \omega) = \omega$。最後に、$\omega^2 = \omega \cdot \omega$ と $\omega$ には制限があるため、$\omega \cdot \beta + \omega$ および $f(\omega^2) = 0$ の形式ではありません。
3. 証明では、$S$ が静止していることを使用して、$\alpha > 0$ を持つ $\alpha \in S \cap C$ を見つけます。 $f$ が回帰的であることを利用して $\gamma = f(\alpha) < \alpha$ を取得し、$\alpha$ を $C_\gamma$ に置きます。
:::

::: answer chk:club-ulam
1. プロパティ 3. 極限順順序数と後続順順序数は互いに素であり、両方とも不可算の補数を持つため、両方とも $\mu = 0$ を持ちます。それらの結合は、$\omega_1$ から $\{0\}$ を引いたもので、$\mu = 1$ となります。
2. 結合は $\beta > 5$ のセットです。セットの $A_{5, n}$ は空にすることもできます。$\beta > 5$ を含む各 $f_\beta$ が $5$ を $0$ に送信し、次に各 $n \ge 1$ に $A_{5, n} = \emptyset$ を送信する場合です。
3. $f_\beta$ の注射を選択し、$\beta < \omega_1$ ごとに 1 つずつ選択します。証明の残りの部分には最小限の要素が必要です。
:::

## 演習

::: solution exr:club-which-filters
1. フィルター：主要な限外フィルター $\langle \{3\} \rangle$。
2. 理想的な、フレシェフィルターの二重。 $\emptyset$ が含まれているため、これはフィルターではありません。
3. フィルター: $10$ の倍数のセットの主フィルター。
4. どちらでもない。 $\{0, 1\} \cap \{2, 3\} = \emptyset$ なのでフィルターではありません。 $\omega$ が含まれているため、これは理想的ではありません。
5. どちらでもない。セット $\omega \setminus \{0, 1, 2\}$ と $\omega \setminus \{3, 4, 5\}$ はメンバーであり、それらの交差には 6 つの点がありません。 $\omega$ が含まれているため、理想的ではありません。
:::

::: solution exr:club-three-point
1. 限外フィルターは $\langle \{a\} \rangle$、$\langle \{b\} \rangle$、$\langle \{c\} \rangle$ です。それぞれに、そのポイントを含む 4 つのセットがあります。最初の 2 つは $\{a, b\}$ を含みます。
2. $\{a, b\} \cap \{a, c\} = \{a\}$ はメンバーではないため、プロパティ 4 は失敗します。
3. $\langle A \rangle$ には、$A \subseteq \{a, b\}$ の場合に限り、$\{a, b\}$ が含まれます。したがって、$\langle \{a\} \rangle$、$\langle \{b\} \rangle$、$\langle \{a, b\} \rangle$ の 3 つがあります。
:::

::: solution exr:club-clubs-omega1
1. クラブ: 無制限であり、少なくとも $\omega^\omega$ の順序数の上限は少なくとも $\omega^\omega$ です。
2. クラブではありません。そのメンバーは後継者であり、$\omega^2$ はメンバー $\omega \cdot n + 1$ の上位であるため、セットは閉じられていません。
3. クラブではありません。セットには各 $\omega \cdot \beta + \omega$ が含まれているため、制限はありません。ただし、$\omega^2$ はメンバー $\omega \cdot (n + 1)$ の最高値であり、$\omega^2$ は限界の限界であるため、セットは閉じられていません。
4. @prop:club-fixed-points によるクラブ: これらはノーマル マップ $\alpha \mapsto \omega^\alpha$ の固定点です。
5. クラブではありません。閉じていますが、$\omega^2 + 1$ によって境界されています。
:::

::: solution exr:club-ultrafilter-char
1. $U$ を限外フィルターとします。 $A_i$ の結合は $S \in U$ であるため、@prop:club-ultrafilter-char のパート 3 と $k$ の誘導により、一部の $A_i \in U$ になります。 2 つの素なセットは、それらの共通部分が空であるため、両方とも $U$ に存在しません。逆に、$S$ の $A$ と $S \setminus A$ へのパーティションに条件を適用します。
2. $A \cup B \in U$ にしましょう。 $S$ を $A$、$B \setminus A$、および $S \setminus (A \cup B)$ に分割します。ちょうど 1 つの部分が $U$ にあり、最後の部分ではなく、その補数が $U$ にあります。つまり、$A \in U$、または $B \setminus A \in U$、そして $B \in U$ になります。
3. ファミリ $U_A = \{B \cap A : B \in U\}$ は、$B \in U$ の $B \cap A \in U$ 以降、$U$ にある $A$ のサブセットのファミリです。したがって、それには $\emptyset$ ではなく $A$ が含まれており、$A$ 内のスーパーセットと交差の下で閉じられています。 $C \subseteq A$ の場合は、$C \in U$、または $S \setminus C \in U$ の次に $A \setminus C = (S \setminus C) \cap A \in U_A$。
:::

::: solution exr:club-finite-principal
1. $F = \langle A \rangle$ の場合、そのメンバーの共通部分は $A$ であり、$F$ 内にあります。逆に、$K$ を $K \in F$ との交点とします。各メンバーには $K$ が含まれており、$K$ の各スーパーセットは $F$ にあるため、$F = \langle K \rangle$ になります。
2. $E \setminus A$ が有限になるように $A$ を設定します。ここで、$E$ は偶数のセットです。 @chk:club-filtersでは非プリンシパルです。 $E$ が含まれていますが、これは有限ではないため、フレシェ フィルターではありません。これはウルトラフィルターではありません。$E$ からいずれかのセットを引いた値は無限であるため、$4$ の倍数もその補数も含まれません。
3. $A$ を有限とします。有限集合 $S \setminus A$ は、@prop:club-finite-principal により $U$ にありません。ということで$A \in U$。
:::

::: solution exr:club-two-clubs
1. 両方のセットが閉じているため、交差点は閉じています。バウンドの場合は、$\beta < \omega_1$ とします。 $c_0$ を $\beta$ を超える $C$ の最小要素とし、$d_n$ を $c_n$ を超える $D$ の最小要素とし、$c_{n+1}$ を $d_n$ を超える $C$ の最小要素とする。これらの点の最高値 $\alpha$ は、可算極限順順序数です。 $C \cap \alpha$ と $D \cap \alpha$ はどちらも $\alpha$ で共同最終なので、$\alpha \in C \cap D$ になります。
2. $C' \subseteq C$。$C$ は閉じているため。 $\alpha$を$\sup (C' \cap \alpha) = \alpha$で極限とし、$\gamma < \alpha$とする。 $\delta \in C'$ と $\gamma < \delta < \alpha$ があり、$C \cap \delta$ は $\delta$ の共同最終であるため、$C$ の点は $\gamma$ と $\delta$ の間にあります。したがって、$C \cap \alpha$ は $\alpha$ および $\alpha \in C'$ の共同最終となります。境界については、$\beta$ の上の $C$ の点 $c_0 < c_1 < \dots$ を取得します。彼らの最高値は$C'$にあります。
:::

::: solution exr:club-stationary-unbounded
1. $S$ が $\beta$ によって境界されている場合、テール $\{\xi : \xi > \beta\}$ は $S$ から独立したクラブになります。
2. $C$ を $\omega_2$ のクラブとします。 $\xi < \omega_1$ の場合、$\eta < \xi$ を含むすべての $c_\eta$ を上回る $C$ の最小要素を $c_\xi$ とします。これらは $\aleph_2$ 順序数よりも小さいため、その上限は $\omega_2$ を下回り、$c_\xi$ が存在します。 $\alpha = \sup_{\xi < \omega_1} c_\xi$にしましょう。次に、$\omega_2$ が通常であるため、$\alpha < \omega_2$、$C$ が閉じているため、$\alpha \in C$ になります。ポイント $c_\xi$ は $\alpha$ で最終的なので、$\operatorname{cf} \alpha \le \omega_1$ になります。可算集合 $X$ が $\alpha$ の最終であるとします。 $x \in X$ の場合、$\xi_x$ を $\xi$ と $c_\xi > x$ の最小値とします。可算多くの $\xi_x$ はいくつかの $\eta < \omega_1$ によって境界され、さらに各 $x \in X$ の $c_\eta > x$ によって境界されるため、$X$ は最終的ではありません。したがって、$\operatorname{cf} \alpha = \omega_1$。
3. パート 2 の @prop:club-cof-omega-stationary および $T$ のセット $S$ は素であり、静止しています。クラブ フィルターに $S$ が含まれている場合、クラブは $S$ 内にあり、$T$ を見逃します。 $\omega_2 \setminus S$ が含まれている場合、クラブは $S$ を見逃すことになります。どちらも不可能です。
:::

::: solution exr:club-ultralimit
1. $L = \lim_U x_n$ と $M = \lim_U y_n$ とします。 $\varepsilon > 0$ の場合、$n$ と $|x_n - L| < \varepsilon / 2$ および $|y_n - M| < \varepsilon / 2$ のセットは $U$ にあり、その上に $|x_n + y_n - L - M| < \varepsilon$ があります。商品の場合は、$n$をそれぞれ$|x_n| \le B$とします。次に $|x_n y_n - LM| \le B |y_n - M| + |M| |x_n - L|$ と、同じ引数が $\varepsilon / 2$ の代わりに十分小さい $\delta$ で機能します。
2. $L > M$ と仮定し、$\varepsilon = (L - M)/2$ とします。 $n$ と $x_n > L - \varepsilon$ および $y_n < M + \varepsilon$ のセットは $U$ にあるため、空ではありません。このような$n$、$y_n < x_n$にとっては矛盾です。
3. $n$ と $|x_n - L| < \varepsilon$ の集合は有限であるため、@exr:club-finite-principal による $U$ になります。シーケンス $(-1)^n$ には、偶数を含む各 $U$ に沿った制限 $1$ と、その他に沿った制限 $-1$ があります。セクション 9.2 では、両方の種類が存在することを示しています。
:::

::: solution exr:club-count-filters
1. プログラムは、$0, 1, 3, 7, 15$ フィルターと $0, 1, 2, 3, 4$ ウルトラフィルターを検索します。
2. 交差のテストを行わない場合、プログラムは、$S$ を含み、$\emptyset$ を省略し、スーパーセットの下で閉じられているファミリーをカウントします。このうち $0, 1, 4, 18$ と $166$ が見つかります。これらは、空のファミリと $\mathcal{P}(S)$ 以外のサブセットのクローズド ファミリです。
3. $S = \{0, 1\}$ の場合、ファミリーは $\{S\}$、$\{S, \{0\}\}$、$\{S, \{1\}\}$、および $\{S, \{0\}, \{1\}\}$ です。 $\{0\} \cap \{1\} = \emptyset$ 以降、最後のものはフィルターではありません。
:::

::: solution exr:club-ultrafilter-exists
ファミリ $\mathcal{B}$ は、$\mathcal{B}$ の各有限サブファミリーが $\mathcal{T}$ 内にある場合に限り、$\mathcal{T}$ 内にあります。$F \cup \mathcal{B}$ の有限交差プロパティは、一度に有限数の $\mathcal{B}$ メンバーに関係します。したがって、$\mathcal{T}$ には有限の性質があります。 $F$ には有限交差特性があるため、$\emptyset$ が含まれます。 Tukey の補題によれば、最大メンバーは $\mathcal{B}$ になります。

$F$、または $\mathcal{B}$ の 2 つのメンバーの交差、またはメンバーのスーパーセットを追加すると、$F \cup \mathcal{B}$ の有限交差プロパティが維持されます。最大化により、$\mathcal{B}$ には $F$ が含まれ、交差とスーパーセットの下で閉じられます。 $\emptyset$ ではなく $S$ が含まれるため、フィルターになります。 $A \subseteq S$にしましょう。 $\mathcal{B} \cup \{A\} \notin \mathcal{T}$ の場合、一部の $B \in \mathcal{B}$ には $B \cap A = \emptyset$ があるため、$B \subseteq S \setminus A$ と $S \setminus A \in \mathcal{B}$ になります。 $\mathcal{B} \cup \{A\} \in \mathcal{T}$ の場合は、最大値により $A \in \mathcal{B}$ になります。つまり、$\mathcal{B}$は限外フィルターです。
:::

::: solution exr:club-ramsey
1. $X_0 = \omega$ にしましょう。無限の $X_k$ が与えられた場合、$h_k = \min X_k$ とします。 $i = 0, 1$ の 2 つのセット $\{m \in X_k : m > h_k, c(h_k, m) = i\}$ のうち、少なくとも 1 つは無限です。最初の値が無限の場合は $i_k$ を $0$、そうでない場合は $1$ とし、$X_{k+1}$ を $i_k$ のセットとします。選択の余地はありません。ある色の $i$ は、無限に多くの $k$ の $i_k$ と等しくなります。 $h_k$と$i_k = i$のセットを$H$とします。 $j < k$なら$h_k \in X_k \subseteq X_{j+1}$、つまり$c(h_j, h_k) = i_j = i$。
2. @thm:club-ramsey の証明では、セット $R^0_n, \dots, R^{r-1}_n$ は $U$ のセットを分割するため、@exr:club-ultrafilter-char によって、正確に 1 つが $U$ に存在します。証明の残りの部分は同じで、$r$ は $\{n : f(n) = i\}$ を設定します。
3. $x_n < x_m$ の場合は $n < m$ と $0$、$x_n > x_m$ の場合は $1$ のペアに色を付けます。無限同種セットには、増加または減少するサブシーケンスのインデックスがリストされます。
:::

::: solution exr:club-fodor
$C$ を $S$ から独立したクラブとし、$\alpha \in S$ の $f(\alpha) = \sup (C \cap \alpha)$ を $\sup \emptyset = 0$ とします。続いて$f(\alpha) \le \alpha$。 $f(\alpha) = \alpha > 0$ だとします。後継 $\gamma + 1$ より下の順序数の上限は最大 $\gamma$ であるため、$\alpha$ が限界となります。次に、$\alpha \in C$。$C$ は閉じていますが、$\alpha \in S$ です。したがって、$f$ は回帰的です。 $\gamma < \kappa$ とし、$c$ を $\gamma$ より上の $C$ の最小要素とします。 $f(\alpha) = \gamma$ の場合、$C$ のポイントは $(\gamma, \alpha)$ には存在しないため、$\alpha \le c$ になります。したがって、$\alpha$ と $f(\alpha) = \gamma$ のセットは $c + 1$ によって制限され、@exr:club-stationary-unbounded によって固定されません。
:::

::: solution exr:club-ulam
$U$ を $\lambda^+$ 上のそのような限外フィルターにします。テキストにあるように、$U$ には最大 $\lambda$ のサイズのセットが含まれておらず、最大 $\lambda$ のセットの和集合が $U$ にある場合、セットの 1 つが含まれます。それぞれの $\beta < \lambda^+$ には $|\beta| \le \lambda$ があります。選択により、インジェクション $f_\beta : \beta \to \lambda$ を修正し、$\alpha < \lambda^+$ および $\nu < \lambda$ には $A_{\alpha, \nu} = \{\beta : \alpha < \beta, f_\beta(\alpha) = \nu\}$ を使用します。行内のセットは互いに素であり、列の和集合は $\{\beta : \beta > \alpha\}$ であり、その補数のサイズは最大でも $\lambda$ です。したがって、各 $\alpha$ の一部の $A_{\alpha, \nu}$ が $U$ にあります。 $\nu_\alpha$ をそのような最小の $\nu$ とします。 $\lambda^+$ から $\lambda$ へのマップ $\alpha \mapsto \nu_\alpha$ は単射的ではありません。 2 つのインデックス $\alpha \ne \alpha'$ と $\nu_\alpha = \nu_{\alpha'}$ では、$U$ で 2 つの素なセットが得られ、矛盾します。
:::

::: solution exr:club-tarski
これは読書の練習です。セクション 9.7 と同様に、値 $0$ および $1$ をメジャーのセット $1$ のファミリーとして各メジャーを書き込みます。次に、証明のステップを @thm:club-ultrafilter-exists の証明のステップと比較します。ここで、フィルターのチェーンが表示され、チェーンの和集合が上限として機能します。
:::

::: solution exr:club-fodor-paper
これは読書の練習です。セット上の各仮説をクラブと @def:club-stationary の言語に翻訳します。次に、証明で対角交差が明示的にまたは別の形式で使用されている場所を見つけて、それを @prop:club-diagonal と比較します。
:::

::: solution exr:club-ulam-paper
これは読書の練習です。メジャーを @thm:club-ulam のように記述し、行列のセットを @eq:club-ulam-matrix のように記述します。引数が使用するメジャーのプロパティ (可算多くの集合にわたる加法性、点の値、$0$ と $1$) を確認します。
:::

::: solution exr:club-ramsey-paper
これは読書の練習です。 9.3 節と同様に、紙の色を $[\omega]^k$ の関数として記述します。次に、同次集合の構築を @thm:club-ramsey の証明と @exr:club-ramsey を選択しない証明と比較します。
:::
