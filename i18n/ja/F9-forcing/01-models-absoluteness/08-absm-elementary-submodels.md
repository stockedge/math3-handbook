---
title: 可算基本サブモデル
---

可算サブモデルは、サイズ $\aleph_1$ のセットに関するステートメント用のそれ自体のツールでもあります。

通常の数えられない $\theta$ として、ステージ $V_\beta$ の代わりに $H(\theta)$ を使用します。 @thm:absm-h-kappa は、すべての公理を同時に対象とした、べき乗集合公理のない ZFC のモデルです。

$X \preccurlyeq H(\theta)$、つまり $(X, \in)$ が $(H(\theta), \in)$ (@def:lsk-elementary-substructure) の基本部分構造であるとします。このプロパティはほとんど 1 つの形式で使用されます。 $b \in H(\theta)$ を $H(\theta) \models \varphi[a_1, \dots, a_n, b]$ を持つ唯一の要素とし、$a_1, \dots, a_n \in X$ とします。続いて$b \in X$。実際、$H(\theta) \models \exists y\, \varphi[a_1, \dots, a_n]$ なので、タルスキーとヴォート (@thm:lsk-tarski-vaught) のテストによれば、一部の $b' \in X$ は $\varphi$ および $b' = b$ を満たします。言葉で言えば、 *$X$ の要素から $H(\theta)$ で定義できるものは、$X$ にあります*。

::: example ex:absm-submodel-elements ($X$ には何が入っていなければなりませんか)
$X \preccurlyeq H(\theta)$ にしましょう。空集合は定義できるので、$0 \in X$。 $n$ の後継は $n$ から定義できるので、帰納法により $1, 2, 3, \dots \in X$ になります。セット $\omega$ は最小制限順順序数であるため、$\omega \in X$ になります。セット $X$ には、$\omega + \omega$ と関数 $n \mapsto n^2$ も含まれています。 $\theta > \omega_1$ の場合、$\omega_1 \in X$: これは、$\omega$ からの関数を持たない最小順序の $\alpha > 0$ です。 $H(\theta)$ は、$\omega$ から可算順序数へのすべての関数が含まれているため、これは正しいです。

しかし、$X$ が可算である場合、$\omega_1$ のほとんどの要素は $X$ にありません。したがって、$X$ は推移的ではありません: $\omega_1 \in X$ および $\omega_1 \not\subseteq X$。
:::

::: proposition prop:absm-submodels (可算基本サブモデル)
$\theta$ を通常の不可算基数とし、$X \preccurlyeq H(\theta)$ を可算基数とします。

1. $\omega \subseteq X$。 $a \in X$ が可算であれば、$a \subseteq X$。
2. $X \cap \omega_1$ は可算極限順順序数です。 $\delta_X$ と書きます。
3. 各 $p \in H(\theta)$ のセット
$$ \{X \cap \omega_1 : X \preccurlyeq H(\theta), \ X \text{ countable}, \ p \in X\} $$
$\omega_1$ のクラブが含まれています。
4. $X$ の崩壊 $M$ は、べき集合公理を持たない ZFC の可算推移モデルです。 $\theta > \omega_1$ と $\pi : X \to M$ が同型の場合、$\alpha < \delta_X$ の場合は $\pi(\alpha) = \alpha$、$\pi(\omega_1) = \delta_X = \omega_1^M$ になります。
:::

::: proof
*パート 1.* この例では、$\omega \subseteq X$ を示します。 $a \in X$ を可算かつ空ではないものとします。 $\omega$から$a$への機能があります。これは $H(\theta)$ の可算サブセットであるため、@lem:absm-h-kappa のパート 3 による $H(\theta)$ の要素です。したがって、$H(\theta)$ は「$\omega$ から $a$ への関数がある」を満たします。 Tarski と Vaught のテストによると、一部の $f \in X$ はそのような機能です。それぞれの $n \in \omega$、$f(n)$ は $f$ と $n$ から定義できるため、$f(n) \in X$ になります。ということで$a = \{f(n) : n \in \omega\} \subseteq X$。

*パート 2.* $\alpha \in X \cap \omega_1$ にしましょう。次に、$\alpha$ は可算であるため、パート 1 により $\alpha \subseteq X$ となります。したがって、$X \cap \omega_1$ は順順序数の推移的なセットであり、順順序数です。 $X$ のように可算です。 $\alpha \in X$ の場合は $\alpha + 1 \in X$ となるため、極限順序数になります。

*パート 3.* 再帰によって $\alpha < \omega_1$ に対する可算集合 $X_\alpha \preccurlyeq H(\theta)$ を選択します。 $X_0$ は、$p \in X_0$ (@thm:lsk-downward) を含む任意の可算基本サブモデルです。 $X_{\alpha + 1}$ を、サブセットとして $X_\alpha \cup \{\delta_{X_\alpha}\}$ を含む可算基本サブモデルとする。 $\delta_{X_\alpha} < \omega_1 \le \theta$ は $H(\theta)$ にあるため、これは可能です。制限 $\lambda$ の場合は、$X_\lambda = \bigcup_{\alpha < \lambda} X_\alpha$ とします。これは可算集合です。これは Tarski と Vaught のテストによる基本サブモデルです。実際、パラメータ $a_1, \dots, a_n \in X_\lambda$ はすべて 1 つの $X_\alpha$ にあります。 $H(\theta) \models \exists y\, \varphi[a_1, \dots, a_n]$ の場合、証人はすでに $X_\alpha$ に存在します。

$\delta_\alpha = X_\alpha \cap \omega_1$ にしましょう。次に、$\delta_\alpha \in X_{\alpha + 1}$、つまり $\delta_\alpha < \delta_{\alpha + 1}$ です。制限 $\lambda$ には、$\delta_\lambda = \bigcup_{\alpha < \lambda} \delta_\alpha$ があります。したがって、$\alpha \mapsto \delta_\alpha$ は、$\omega_1$ から $\omega_1$ への厳密に増加する連続関数です。 $\delta_\alpha \ge \alpha$ 以降、範囲 $C$ は無制限です。閉じています: $\gamma < \omega_1$ が $C$ の要素 $\delta_\alpha$ の極限である場合、$\lambda$ をこれらの $\alpha$ の上限とします。これは、$\omega_1$ および $\gamma = \delta_\lambda \in C$ より下の極限順序です。したがって、$C$ はクラブであり、指定されたセットのサブセットです。

*パート 4.* 累乗セットのない ZFC の公理はすべて $H(\theta)$ で真であるため、$X$ と $M$ でも真です。 $\alpha < \delta_X$ の場合、$\alpha \in X$ と $\delta_X \subseteq X$ は推移的です。つまり、$\pi(\alpha) = \alpha$ by @lem:absm-collapse。その補題のパート 1 によると、$\pi(\omega_1) = \{\pi(\alpha) : \alpha \in X \cap \omega_1\} = \delta_X$。 $H(\theta)$ は「$\omega_1$ が最初の不可算順序数である」を満たすため、$M$ は $\pi(\omega_1)$ についてこれを満たします。
:::

パート 3 の証明では、サブモデルの $\omega_1$ の多くの選択肢に対して選択公理を使用します。 $\theta = \omega_1$ の場合は許可されます。この場合、$H(\theta)$ のすべての要素は可算であるため、パート 1 によって、可算可能な各 $X \preccurlyeq H(\omega_1)$ は推移的になります。

@fig:absm-collapse は $\theta = \omega_3$ の場合を示します。

::: figure fig:absm-collapse {fig=f9-absm-collapse width=0.95}
可算 $X \preccurlyeq H(\omega_3)$ とその崩壊 $M$。上の行: $H(\omega_3)$ の順序数。$X$ の順序数は太い部分と点で示されます。 $X$ には、$\delta_X$ より下のすべての順序数が含まれますが、$\delta_X$ から $\omega_1$ までの順序数は含まれません。下の行: $M$ の順序数。ギャップは閉じられ、$\omega_1$ は $\delta_X$ になり、$\omega_2$ は $X \cap \omega_2$ の注文タイプになります。
:::

この図では、順序数 $\omega_1 + \beta$ と $\beta < \delta_X$ は $\delta_X + \beta$ になります。 $H(\omega_3)$ が $\omega_1$ と $\omega_2$ について述べていることはすべて、$M$ は 2 つの可算順序数について述べています。

## サブモデルの使用方法

::: example ex:absm-submodel-club (クラブには $\delta_X$ が含まれています)
$C$ を $\omega_1$ のクラブとし、$X \preccurlyeq H(\omega_2)$ を $C \in X$ で数えられるものとします。 $\delta_X \in C$ を示します。それぞれの $\beta < \delta_X$ には $\beta \in X$ があり、$H(\omega_2)$ は「$\gamma \ge \beta$ を持つ $\gamma \in C$ がある」を満たします。つまり、$X$、$\beta \le \gamma < \delta_X$にはそのような$\gamma$があります。したがって、$C$ は $\delta_X$ では無制限です。 $C$が閉じているので、$\delta_X \in C$。

$X$ に可算多くのクラブが含まれている場合、$\delta_X$ はそのすべてに含まれるため、それらの交差は空ではありません。
:::

テキストには「$\theta$ を十分な大きさにしましょう」とよく書かれています。これは、証明のすべてのセットと、証明がそれらを使用する限りのその検出力セットが $H(\theta)$ にあることを意味します。

::: check chk:absm-elementary-submodels
1. $X \preccurlyeq H(\omega_2)$ を可算とします。 $\delta_X \in X$ですか？ $\mathcal{P}(\omega) \in X$ですか？
2. $X \preccurlyeq H(\omega_2)$ を可算とし、$f \in X$ を $\omega_1$ から $\omega_1$ への関数とします。各 $\alpha < \delta_X$ の $f(\alpha) < \delta_X$ を表示します。
3. 可算$X \preccurlyeq H(\omega_1)$の崩壊とは何ですか?
:::
