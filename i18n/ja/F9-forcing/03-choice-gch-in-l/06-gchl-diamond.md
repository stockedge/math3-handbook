---
title: 各サブセットの推測
---

誰かが $\omega_1$ のサブセット $A$ を考えて、それを下から私たちに示します。 $\alpha$ の時点で、$A \cap \alpha$ が見られました。どの $A$ が来るかを知る前に、可算な $\alpha$ ごとに、事前に $A \cap \alpha$ の推測を書き留める必要があります。 $2^{\aleph_1}$ セット $A$ と $\aleph_1$ の推測のみがあります。 1 つの推測リストが、多くの場所の各 $A$ に対して正しいでしょうか?

これは多すぎるようです。 @sec:gchl-computing が示すように、$\omega$ のサブセットと有限時間の場合、それは不可能です。しかし、$\omega_1$ では、場所は極限順序数にすることができ、そこでの $\mathbf{L}$ には決して失敗しない推測のリストがあります。 R. B. ジェンセンは、Suslin の問題 [@jensen1972] の研究でそれを発見しました。

## ジェンセンの原理

$\omega_1$ の [[club-set|club]] は閉じた無制限のサブセットであることを思い出してください。 [[stationary-set|stationary set]] は、各クラブ (@def:club-stationary) を満たす $\omega_1$ のサブセットです。

::: definition def:gchl-diamond (ダイヤモンドの原理)
**ダイヤモンド シーケンス**は、各 $\alpha$ に $A_\alpha \subseteq \alpha$ を含むシーケンス $(A_\alpha : \alpha < \omega_1)$ であり、各 $A \subseteq \omega_1$ に対してセットが次のようになります。
$$ \{\alpha < \omega_1 : A \cap \alpha = A_\alpha\} $$ {#eq:gchl-guess}
静止している。 **ダイヤモンド原理** $\Diamond$ は、ダイヤモンド列が存在することを示しています。
:::

セット $A_\alpha$ は、$\alpha$ での *推測* です。シーケンスが $A \cap \alpha = A_\alpha$ の場合、$\alpha$ で $A$ を「キャッチ」すると言います。 @fig:gchl-diamond は、セット $A$ と 3 つの推測を示します。

::: figure fig:gchl-diamond {fig=f9-gchl-diamond width=0.95}
$A \subseteq \omega_1$（上の行）を設定し、3か所で$A_\alpha$を推測します。 $\alpha_1$ および $\alpha_3$ では、推測は $A \cap \alpha$ に等しいため、$A$ がそこで捕捉されます。 $\alpha_2$ ではそうではありません。原則 $\Diamond$ は、$A$ が捕らえられる場所が各 $A$ の各クラブと出会うことを示しています。
:::

なぜクラブではなく、固定された一連の場所を求めるのでしょうか? 1 つのリストで 2 つのクラブで 2 セットをキャッチすることはできません。 $A \ne B$ と $\gamma$ が一方のセットにあり、もう一方のセットにない場合は、すべての $\alpha > \gamma$ に対して $A \cap \alpha \ne B \cap \alpha$ になります。したがって、$A$ がキャッチされる場所と $B$ がキャッチされる場所には、順序数 $\alpha \le \gamma$ のみが共通しています。 2 つのクラブは常に $\gamma$ 上で対戦します。固定セットの場合は、すべての人が参加できるスペースがあります。

::: example ex:gchl-even-guess (偶数と奇数の序数)
各順序数の形式は $\lambda + n$ で、制限は $\lambda = 0$ または $\lambda$、および $n \in \omega$ です。 $E \subseteq \omega_1$ を $n$ が偶数の集合とし、$O$ を $n$ が奇数の集合とする。 $\omega_1$ のクラブフィルターはウルトラフィルター (@thm:club-ulam) ではありません。したがって、補数も静止している静止セット $S$ があります。しましょう
$$ A_\alpha = \begin{cases} E \cap \alpha & \text{if } \alpha \in S, \\ O \cap \alpha & \text{if } \alpha \notin S . \end{cases} $$
このシーケンスは、各 $\alpha \in S$ で $E$ をキャッチし、各 $\alpha \notin S$ で $O$ をキャッチします。両方の場所のセットは静止しています。 $\alpha \ge 2$では設定されていない$\{0\} \cup O$をキャッチします。したがって、それはダイヤモンドシーケンスではありません。

$\aleph_1$ の多くの素な固定セットを使用すると、事前に与えられた $\aleph_1$ セットを捕捉できます。 ZFC はそのような固定セットを提供します (F3 のセクション 9.7)。 $\Diamond$ の原則はさらに多くのことを約束します。すべての $2^{\aleph_1}$ サブセットを捕捉し、事前に指定されるものはありません。
:::

## Lの証明

未知のセットの推測をどのように見つけることができるでしょうか?目的は、*最初の反例* を推測することです。各限界 $\alpha$ で、一部のセットがこれまでに行ったすべての推測を回避できるかどうかを尋ねます。 1 つある場合は、$<_{\mathbf{L}}$ の順序で最初のものを次の推測として採用します。最後にセット $A \subseteq \omega_1$ がエスケープした場合、そのような最初の $A$ を取得し、それを可算サブモデルで調べます。そこは$\alpha$あたりで切れています。スモールワールドでは、$A \cap \alpha$ が $\alpha$ を下回る最初のセットであると言われています。つまり、$\alpha$ は私たちの推測であり、$A$ は逃げられません。

証明には多くの詳細が含まれます。最初に読むときはスキップできます。この章の残りの部分では、上記のアイデアとステートメントで十分です。

::: theorem thm:gchl-diamond (ジェンセン)
$\mathbf{V} = \mathbf{L}$ の場合、$\Diamond$ が成立します。
:::

::: proof
極限順序 $\alpha \le \omega_1$ の場合、セット $C \subseteq \alpha$ は、$\alpha$ で制限がなく、$\sup(C \cap \gamma) = \gamma$ を含む各極限順序 $\gamma < \alpha$ を含む場合、$\alpha$ のクラブと呼ばれます。値がペアである $\alpha$ 上の関数 $s$ の場合、ペア $(A, C)$ の次のプロパティを考慮します。
$$ P(\alpha, s, A, C) : \quad A \subseteq \alpha, \ C \text{ is a club in } \alpha, \text{ and } A \cap \gamma \ne A_\gamma \text{ for each } \gamma \in C , $$ {#eq:gchl-escape}
ここで、$A_\gamma$ は $s(\gamma)$ の最初のコンポーネントです。 $A$ は、クラブ $C$ での $s$ の推測から逃れられると書かれています。その中のすべての量化子は有界であるため、推移的なセットでは絶対です。

*シーケンスの定義* $\alpha < \omega_1$に対して$s(\alpha) = (A_\alpha, C_\alpha)$を帰納的に定義します。

- $\alpha$ を極限順序数とします。 $(A, C)$ と $P(\alpha, s \restriction \alpha, A, C)$ のペアがある場合、$(A_\alpha, C_\alpha)$ を $<_{\mathbf{L}}$ の順序の最初のペアにします。無い場合は$A_\alpha = C_\alpha = \emptyset$とします。
- $\alpha$が$0$または後継の場合は$A_\alpha = C_\alpha = \emptyset$とします。これらの場所は何の役割も果たしません。

$(A_\alpha : \alpha < \omega_1)$ はダイヤモンド配列であると主張します。そうではないとしましょう。次に、一部の $A \subseteq \omega_1$ では、$A$ が捕らえられる場所のセットは静止していないため、クラブ $C$ から素になります。これは、$P(\omega_1, s, A, C)$ が成り立つことを示しています。 $(A, C)$ を、$<_{\mathbf{L}}$ の順序でこのプロパティを持つ最初のペアとします。

*すべては $L_{\omega_2}$ にあります。* @lem:gchl-subsets、$A, C \in L_{\omega_2}$ によって作成されます。可算 $\alpha$ の場合、$\alpha$ のサブセットの各ペア $(A', C')$ は $H(\omega_1) = L_{\omega_1}$ (@exr:cstr-h-omega-one) にあります。セット $L_{\omega_2}$ は、べき乗セット公理および $\sigma$ (@prop:cstr-l-kappa) なしで ZF を満たします。したがって、$L_{\omega_2}$ 内で $s$ の再帰を実行できます。各ステップで、$L_{\omega_2}$ は $\mathbf{V}$ と同じペアを見て、プロパティ $P$ を正しく判断し、@prop:gchl-order-absolute によってペアを正しく比較します。したがって、再帰により同じ関数が得られ、$s \in L_{\omega_2}$ になります。

*定義可能性* 順序数 $\omega_1$ は、パラメータなしで $L_{\omega_2}$ で定義できます (@ex:gchl-collapse-omega-two)。したがって、関数 $s$ は再帰によってそこで定義できます。 $(A, C)$ のペアは $P(\omega_1, s, A, C)$ との最初のペアであり、$L_{\omega_2}$ は $<_{\mathbf{L}}$ の最初のセグメントです。したがって、このペアは $L_{\omega_2}$ でも定義できます。

*可算サブモデル。* $X \preccurlyeq L_{\omega_2}$ を可算 (@thm:lsk-downward) とします。次に、$\omega_1$、$s$、$A$、および $C$ は定義できるため、$X$ に含まれます。 @ex:gchl-collapse-omega-two により、$\alpha = X \cap \omega_1$ は可算極限順順序数、崩壊は $\pi : X \to L_\beta$、そして
$$ \pi(\omega_1) = \alpha, \qquad \pi(A) = A \cap \alpha, \qquad \pi(C) = C \cap \alpha . $$

*$s$のイメージ* $s$の要素は、$(\gamma, s(\gamma))$と$\gamma < \omega_1$のペアです。このようなペアは、$\gamma \in X$ の場合、正確には $X$ にあり、つまり $\gamma < \alpha$ になります。 $\gamma < \alpha$ の場合、セット $s(\gamma) = (A_\gamma, C_\gamma)$ は $X$ 内にあり、$A_\gamma$ および $C_\gamma$ は $\gamma \subseteq X$ のサブセットです。したがって、$\pi$ は $A_\gamma$ および $C_\gamma$ を移動させず、$s(\gamma)$ および $(\gamma, s(\gamma))$ を移動させません。つまり$\pi(s) = \{(\gamma, s(\gamma)) : \gamma < \alpha\} = s \restriction \alpha$。

*$L_\beta$ の発言* $L_{\omega_2}$ は、「$(A, C)$ は $P(\omega_1, s, A, C)$ との最初のペアである」という文を満たします。マップ $\pi$ は、基本サブモデルからの同型写像です。したがって、$L_\beta$は満たされます
$$ (A \cap \alpha, C \cap \alpha) \text{ is the first pair with } P(\alpha, s \restriction \alpha, A \cap \alpha, C \cap \alpha) . $$
これは$\mathbf{V}$にも当てはまりますか？プロパティ $P$ は絶対です。 @thm:gchl-condensation により、文 $\sigma$ は $L_\beta$ で true となるため、$L_\beta$ は正しい順序 $<_{\mathbf{L}}$ を持ち、これは初期セグメントになります。プロパティ $P$ を持つ小さいペアは $L_\beta$ にあり、$L_\beta$ がそれを認識します。したがって、このステートメントは $\mathbf{V}$ に当てはまります。

*終わり* 順序数 $\alpha$ は極限順序数です。したがって、シーケンスの定義によれば、$(A_\alpha, C_\alpha) = (A \cap \alpha, C \cap \alpha)$ となります。特に$A \cap \alpha = A_\alpha$。ただし、$C \cap \alpha$ は $\alpha$ のクラブであるため、$C$ は $\alpha$ で制限されておらず、$C$ がクローズされているため、$\alpha \in C$ になります。 $C$ を選択すると、$A \cap \alpha \ne A_\alpha$ になります。これは矛盾です。
:::

オーダーの 2 つの用途は異なるサイズです。再帰では、可算 $\alpha$ の最初のペアを選択します。矛盾による証明では、$\omega_1$ の最初のペアを選択します。凝縮補題は 2 つの選択肢を比較します。これは、任意選択関数では機能しません。

## 推測から連続体仮説へ

::: proposition prop:gchl-diamond-ch (ダイヤモンドはCHを意味します)
$\Diamond$ が成立する場合は、$2^{\aleph_0} = \aleph_1$ になります。
:::

::: proof
$(A_\alpha : \alpha < \omega_1)$ をダイヤモンド列とし、$x \subseteq \omega$ とします。したがって、$x$ も $\omega_1$ のサブセットです。セットの$\{\alpha < \omega_1 : \alpha \ge \omega\}$はクラブなので、$x \cap \alpha = A_\alpha$を備えた$\alpha \ge \omega$があります。 $x \subseteq \omega \subseteq \alpha$ として、これは $x = A_\alpha$ となります。したがって、各実数はリスト $(A_\alpha : \alpha < \omega_1)$ 内にあり、最大でも $\aleph_1$ の実数が存在します。カントールの定理によれば、少なくとも $\aleph_1$ があります。
:::

この証明では、有界集合 $A$ に対してのみ原則が使用されます。無制限の $A$ の場合、推測はさらに多くのことを言います。数えられる場所にある $\omega_1$ のすべてのサブセットについて何かを言います。これが、$\Diamond$ が $\omega_1$ ステップの構築に非常に役立つ理由です。このような構造では、$2^{\aleph_1}$ 個の考えられる障害物に対処する必要があり、$\aleph_1$ 個のステップしかありません。 $\Diamond$ では、1 つの推定障害物を使用してステップ $\alpha$ を処理します。次のセクションでは、Suslin の問題についてこれを行います。

::: example ex:gchl-implications (影響の連鎖)
私たちは ZFC で次のことを証明しました。
$$ \mathbf{V} = \mathbf{L} \ \Longrightarrow \ \Diamond \ \Longrightarrow \ 2^{\aleph_0} = \aleph_1 \ \Longrightarrow \ 2^{\aleph_0} < 2^{\aleph_1} . $$
最初の矢印は @thm:gchl-diamond、2 番目の矢印は @prop:gchl-diamond-ch です。 3 つ目は、カントールの定理による $2^{\aleph_0} = \aleph_1 < 2^{\aleph_1}$ です。

ZFC が一貫している場合、ZFC で矢印を方向転換することはできません。 1 番目と 3 番目のモデルでは、強制法によりモデルが得られます。1 つは $\Diamond$ と新しい実数、もう 1 つは $2^{\aleph_0} = \aleph_2$ と $2^{\aleph_1} = \aleph_3$ です (第 6 章から第 8 章)。 2 番目のものでは、Jensen は $\Diamond$ が false [@devlinjohnsbraten1974] である CH のモデルを発見しました。私たちはこれを証明しません。
:::

@fig:gchl-implications はさらに 2 つの結果を伴うチェーンを描画します。

::: figure fig:gchl-implications {fig=f9-gchl-implications width=0.95}
この章の $\mathbf{V} = \mathbf{L}$ から続く内容。それぞれの矢印は、ZFC が証明する暗示と、その証明の場所を示しています。最も弱いステートメントは右側にあります。 GCH と $\Diamond$ は両方とも CH を与え、$\Diamond$ も Suslin ツリーを与えます。
:::

::: check chk:gchl-diamond
1. $(A_\alpha)$ をダイヤモンド列とします。推測の多くを有限に変更します。やはりダイヤモンド系列でしょうか？すべての後続順序数で推測を変更したらどうなるでしょうか?
2. @thm:gchl-diamond の証明の再帰で 2 番目のコンポーネント $C_\alpha$ が含まれるのはなぜですか?
3. シーケンスは、$\alpha \ge \omega$ の場所で各 $A \subseteq \omega_1$ を少なくとも 1 回キャッチします。 CHもフォローしてる？
4. @thm:gchl-diamond の証明では、$\alpha$ が極限順順序数であることがどこで使用されていますか?
:::
