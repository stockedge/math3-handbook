---
title: Fodor's lemma
---

各ポイントをそれ自体の下に送信する一連の順序数の関数は、ポイントを押し下げます。固定セットでは、それらをさまざまな値に押し下げることはできません。これが Fodor の補題であり、定常集合が重要である理由です。

::: definition def:club-regressive (Regressive function)
$S \subseteq \kappa$ にしましょう。関数 $f : S \to \kappa$ は、$\alpha > 0$ を含む各 $\alpha \in S$ に対する $f(\alpha) < \alpha$ の場合、**回帰**です。
:::

::: lean def:club-regressive
:::

たとえば、$\omega_1$ より下の制限順序では、$\omega \cdot \beta + \omega$ を $\beta$ に送信し、他の制限を $0$ に送信するマップは回帰的です。 $\omega$ では、正の数のマップ $n \mapsto n - 1$ は回帰的かつ単射的です。次の定理は、通常の不可算基数の定常部分集合では、回帰関数は単射関数ではないことなどを示しています。

::: theorem thm:club-fodor (Fodor's lemma)
$\kappa$ を通常の不可算基数、$S \subseteq \kappa$ を静止、$f : S \to \kappa$ を回帰とする。次に、セット $\{\alpha \in S : f(\alpha) = \gamma\}$ が静止するような $\gamma < \kappa$ があります。
:::

この定理を **Fodor の補題**、または *pressing-down lemma* と呼びます。

::: proof
そうでないと仮定してください。次に、各 $\gamma < \kappa$ について、集合 $A_\gamma = \{\alpha \in S : f(\alpha) = \gamma\}$ は固定ではなく、$C_\gamma \cap A_\gamma = \emptyset$ を含むクラブ $C_\gamma$ が存在します。選択公理に従って、各 $\gamma$ に対してそのようなクラブを修正します。 $C = \Delta_{\gamma < \kappa} C_\gamma$にしましょう。 @prop:club-diagonal のクラブであり、$C \setminus \{0\}$ も同様です。 $S$は固定ですので、$\alpha > 0$では$\alpha \in S \cap C$もございます。 $\gamma = f(\alpha)$にしましょう。次に、$f$ は回帰的であるため、$\gamma < \alpha$ となり、$C$ の定義により、$\alpha \in C_\gamma$ になります。ただし、$\alpha \in A_\gamma$、および$C_\gamma \cap A_\gamma = \emptyset$。これは矛盾です。
:::

::: lean thm:club-fodor
:::

対角線の交差が機能するため、証明は短くなります。この章の冒頭の @fig:club-opening にその記述が示されています。マップ $n \mapsto n - 1$ が示すように、$\kappa = \omega$ では定理は成り立ちません。証明は @prop:club-diagonal で壊れますが、それには $\operatorname{cf} \kappa > \omega$ が必要です。

*$\omega_1$ の結果*。定常セットは無制限 (@exr:club-stationary-unbounded) であり、$\omega_1$ の無制限のサブセットは数えられません。したがって、Fodor の補題は次のようなステートメントを与えます。

1. $f$ がゼロ以外の可算限界順順序数に対する回帰関数である場合、$f$ は不可算集合に対して何らかの値 $\gamma$ を取ります。
2. $\omega_1$ の定常サブセットの回帰関数は単射的ではありません。
3. $S \subseteq \omega_1$ を静止させ、$S = \bigcup_{\gamma < \omega_1} S_\gamma$ をそれぞれの $S_\gamma \subseteq \{\alpha : \alpha > \gamma\}$ とします。次に、一部の $S_\gamma$ が静止しています。 $\alpha \in S$ の場合、$f(\alpha)$ を $\alpha \in S_\gamma$ との最小の $\gamma$ とし、定理を $f$ に適用します。

たとえば、可算限界 $\alpha > 0$ ごとに順序数 $f(\alpha) < \alpha$ を選択します。どのように選択しても、数え切れないほど多くの $\alpha$ が同じ $f(\alpha)$ を受け取ります。これを可算の場合と比較してください。各 $n > 0$ は独自の $n - 1$ を受け取ることができます。

The converse holds too. $S$ が定常でない場合、定常セット (@exr:club-fodor) 上では定数である回帰関数が $S$ にあります。したがって、Fodor の補題は定常集合を特徴づけます。固定セットの詳細については、Jech の書籍 [@jech2003] および Kunen の書籍 [@kunen2011] を参照してください。

::: check chk:club-fodor
1. マップ $\alpha \mapsto 0$ は、ゼロ以外の可算順順序数に対して回帰的ですか?固定の引数セットを持つ値はどれですか?
2. $f$ を上記の例の回帰関数とします。 $f(\omega \cdot 5)$、$f(\omega^2 + \omega)$、$f(\omega^2)$ を見つけます。
3. @thm:club-fodor の証明のどのステップで $S$ が定常であることを使用し、どのステップで $f$ が回帰的であることが使用されますか?
:::
