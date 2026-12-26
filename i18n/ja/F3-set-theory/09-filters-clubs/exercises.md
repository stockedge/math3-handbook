---
title: 演習
---

::: exercise exr:club-which-filters {level=1}
$\omega$ のサブセットのこれらのファミリーのうち、どれがフィルターであり、どれが理想であり、どれがどちらでもないでしょうか?各フィルターについて、それがプリンシパルであるかどうかを示します。

1. $3$ が含まれるセット。
2. 有限集合。
3. $10$ の各倍数を含むセット。
4. 少なくとも 2 つの要素を含むセット。
5. 補数が最大 3 つの要素を持つセット。
:::

::: exercise exr:club-three-point {level=1}
$S = \{a, b, c\}$ にしましょう。

1. $S$ に限外フィルターをリストします。それぞれのメンバーは何人いますか?また、そのうちのどれに $\{a, b\}$ が含まれていますか?
2. $\{\{a, b\}, \{a, c\}, \{b, c\}, \{a, b, c\}\}$ がフィルターではないことを示します。 @def:club-filter のどのプロパティが失敗しますか?
3. $S$ には $\{a, b\}$ を含むフィルターがいくつありますか?
:::

::: exercise exr:club-clubs-omega1 {level=1}
$\omega_1$ のクラブは次のセットのうちどれですか?それぞれの答えに理由を付けてください。

1. $\{\alpha : \omega^\omega \le \alpha < \omega_1\}$。
2. $\{\omega \cdot \alpha + 1 : \alpha < \omega_1\}$。
3. 限界順順序数の限界ではない可算限界順順序数。
4. $\omega_1$ より下のイプシロン番号。
5. $\{\omega \cdot n : n \in \omega\} \cup \{\omega^2\}$。
:::

::: exercise exr:club-ultrafilter-char {level=2}
$U$ を $S$ のフィルターとします。

1. $U$ が限外フィルターであることを証明します。それは、$S$ を有限多数の素セット $A_1, \dots, A_k$ に分割する各分割について、ちょうど 1 つの $A_i$ が $U$ に存在する場合に限ります。
2. パート 1 から @prop:club-ultrafilter-char のパート 3 を推測します。
3. $U$ が限外フィルターであり、$A \in U$ である場合、$\{B \cap A : B \in U\}$ は $A$ の限外フィルターであることを証明します。
:::

::: exercise exr:club-finite-principal {level=2}
1. すべてのメンバーの共通部分が $F$ にある場合に限り、フィルター $F$ がプリンシパルであることを証明します。
2. $\omega$ で、ウルトラフィルターでもフレシェ フィルターでもない非プリンシパル フィルターを見つけます。
3. $S$ の非主限外フィルターに $S$ の各有限サブセットが含まれていることを証明します。
:::

::: exercise exr:club-two-clubs {level=2}
1. @thm:club-club-filter を使用せずに、$\omega_1$ 内の 2 つのクラブ $C$ と $D$ の交点がクラブであることを証明します。 $C$ と $D$ から交互に $c_0 < d_0 < c_1 < d_1 < \dots$ 点を選択します。
2. $C$ を $\omega_1$ のクラブとします。極限順序数 $\alpha < \omega_1$ と $\sup(C \cap \alpha) = \alpha$ の集合 $C'$ がクラブであること、および $C' \subseteq C$ であることを証明します。
:::

::: exercise exr:club-stationary-unbounded {level=2}
$\kappa$ を通常の不可算基数とします。

1. $\kappa$ の各定常サブセットが無制限であることを証明します。
2. 共終順序数 $\omega_1$ が $\omega_2$ の定常集合を形成することを証明します。
3. $\omega_2$ のクラブ フィルターはウルトラフィルターではないと推測します。
:::

::: exercise exr:club-ultralimit {level=2}
$U$ を $\omega$ の限外フィルターとし、$(x_n)$ と $(y_n)$ を実数の有界シーケンスとします。

1. $\lim_U (x_n + y_n) = \lim_U x_n + \lim_U y_n$ と $\lim_U (x_n y_n) = \lim_U x_n \cdot \lim_U y_n$ を証明してください。
2. それぞれの $n$ が $x_n \le y_n$ であれば、$\lim_U x_n \le \lim_U y_n$ であることを証明します。
3. $U$ を非プリンシパルにします。通常の意味で $x_n \to L$ になるときは常に $\lim_U x_n = L$ であることを証明し、$U$ に沿った制限が $U$ に依存する有界シーケンスを見つけます。
:::

::: exercise exr:club-count-filters {level=2 compute=true}
パッケージ `examples/F3/filter` を使用します。

1. $n \le 4$ に対して @alg:club-filters および @alg:club-ultrafilters を実行し、カウント $2^n - 1$ および $n$ を確認します。
2. @alg:club-filters からの交差のテストを削除します。プログラムは現在、$n = 0, 1, 2, 3, 4$ の家族を何人見つけていますか?
3. パート 2 で $n = 2$ のカウントをファミリーのリストで説明します。
:::

::: exercise exr:club-ultrafilter-exists {level=3}
Zorn の補題の代わりに Tukey の補題 (@prop:cho-tukey) を使用して、@thm:club-ultrafilter-exists を再度証明します。 $\mathcal{T}$ を、$F \cup \mathcal{B}$ が有限交差特性を持つようなファミリー $\mathcal{B} \subseteq \mathcal{P}(S)$ のセットとする。 $\mathcal{T}$ が有限の性質を持ち、$\mathcal{T}$ の最大メンバー $\mathcal{B}$ が $F$ を含む限外フィルターであることを示します。
:::

::: exercise exr:club-ramsey {level=3}
1. 選択公理を使用せずに @thm:club-ramsey を証明します。無限セット $X_0 \supseteq X_1 \supseteq \dots$ とポイント $h_k = \min X_k$ を構築します。ここで、$X_{k+1}$ は、$c(h_k, m)$ が定数である $m > h_k$ を含む $m \in X_k$ の無限セットです。次に、$h_k$の色を使用します。
2. $r \ge 2$ ごとに、$r$ 色による配色の定理を証明します。
3. 個別の実数の各シーケンスには単調な部分シーケンスがあると推定します。
:::

::: exercise exr:club-fodor {level=3}
$\kappa$ を通常の不可算基数とし、$S \subseteq \kappa$ を非定常とします。 $\{\alpha \in S : f(\alpha) = \gamma\}$ が各 $\gamma$ に対して制限されるような、$S$ に対する回帰関数 $f$ が存在することを証明します。したがって、@thm:club-fodor の逆が成り立ちます。 $S$ から独立したクラブ $C$ を使用し、$f(\alpha) = \sup(C \cap \alpha)$ にします。
:::

::: exercise exr:club-ulam {level=3}
$\lambda$ を無限基数とします。 $\lambda^+$ には、そのメンバーの最大 $\lambda$ の各ファミリーの共通部分を含む非主限外フィルターが存在しないことを証明します。 @thm:club-ulam の証明に従って、$\beta < \lambda^+$ に $f_\beta : \beta \to \lambda$ を注入します。
:::

::: exercise exr:club-tarski {level=4 source=tarski1930}
タルスキーの 1930 年の論文には、「測度理論への貢献」[@tarski1930] というタイトルが付いています。これには、限外フィルター補題の最初の証明が含まれています。 @thm:club-ultrafilter-exists に対応するステートメントを見つけて、この章の単語を使用して記述します。証明では選択公理のどの形式が使用されますか?また、それはゾーンの補題による証明とどのように比較されますか?
:::

::: exercise exr:club-fodor-paper {level=4 source=fodor1956}
回帰関数 [@fodor1956] に関する Fodor の 1956 年のメモを読んでください。彼の主定理をこの章の言葉で書きましょう。セット上での彼の仮説は「静止」とどのように比較されますか?また、彼の証明は対角交差による @thm:club-fodor の証明とどのように比較されますか?
:::

::: exercise exr:club-ulam-paper {level=4 source=ulam1930}
一般集合論の測度に関する 1930 年のウラムの論文 [@ulam1930] を読んでください。 @thm:club-ulam の行列と、サイズ $\aleph_1$ のセットに対して導かれた結論を求めます。どの仮説をメジャーに適用しますか?また、$0$ と $1$ 以外の値を持つメジャーを考慮しますか?
:::

::: exercise exr:club-ramsey-paper {level=4 source=ramsey1930}
Ramsey の論文「形式論理の問題について」[@ramsey1930] のカラーリングに関する補題を読んでください。その無限の形と有限の形を述べてください。無限形式は @thm:club-ramsey とどのように異なりますか?また、ラムジーはなぜ論理の問題に定理を必要としたのでしょうか?
:::
