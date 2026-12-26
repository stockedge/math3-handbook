---
title: Ulam's theorem
---

ルベーグ測度では、大規模ファミリー内の $[0, 1]$ の各サブセットのサイズが $0$ と $1$ の間になり、そのサイズにより、数え切れないほど多くの素セットが追加されます。セットの各サブセットはこれらのプロパティでサイズを取得できますか?値 $0$ および $1$ のみを取るメジャーについて質問します。 $\omega_1$ では、答えはノーです。

::: theorem thm:club-ulam (Ulam's theorem)
選択公理を仮定します。これら 3 つのプロパティを持つ関数 $\mu : \mathcal{P}(\omega_1) \to \{0, 1\}$ はありません。

1. $\mu(\omega_1) = 1$。
2. $\alpha < \omega_1$ごとに$\mu(\{\alpha\}) = 0$。
3. $\omega_1$ のペアごとに素なサブセットの各シーケンス $(A_n)_{n \in \omega}$ に対する $\mu(\bigcup_n A_n) = \sum_n \mu(A_n)$。
:::

まず、$\mu$ を限外フィルターに変えます。 $U = \{A : \mu(A) = 1\}$にしましょう。プロパティ 3、$\mu(A) + \mu(\omega_1 \setminus A) = 1$ により、$U$ には $A$ またはその補数が含まれますが、両方は含まれません。 $A \subseteq B$の場合は$\mu(B) = \mu(A) + \mu(B \setminus A) \ge \mu(A)$。メジャー $0$ のセットの可算和集合にはメジャー $0$ があります。これを、指定されたセットのサブセットの素の和集合として記述します。したがって、$U$ は、ド モルガンの法則により可算交差点の下で閉じられる限外フィルターであり、シングルトンは含まれません。逆に、このような限外フィルターは 3 つの特性を備えた $\mu$ を与えます。 So @thm:club-ulam says this:

*$\omega_1$ には、*可算交差点の下で閉じている非主限外フィルターはありません。*

このような限外フィルター $U$ には、可算セット $A$ が含まれません。集合 $\omega_1 \setminus A$ は、それぞれ $U$ 内の $\alpha \in A$ の可算多くの集合 $\omega_1 \setminus \{\alpha\}$ の共通部分です。つまり$\omega_1 \setminus A \in U$。同じ引数は、可算共用体 $\bigcup_n A_n$ が $U$ にある場合、一部の $A_n$ は $U$ にあることを示しています。

::: proof
$U$ が、可算交差の下で閉じられる $\omega_1$ 上の非主限外フィルターであるとします。各 $\beta < \omega_1$ は数えられます。選択した公理を使用して、各 $\beta$ に対して注入 $f_\beta : \beta \to \omega$ を修正します。 $\alpha < \omega_1$ と $n \in \omega$ の場合は、次のようにします。
$$
A_{\alpha, n} = \{\beta < \omega_1 : \alpha < \beta \text{ および } f_\beta(\alpha) = n\}。
$$ {#eq:クラブウラムマトリックス}
これは、@fig:club-ulam-matrix に示されている *Ulam マトリックス* です。 It has two properties.

1. *連続するセットは互いに素です。* $\alpha \ne \alpha'$ とします。 $\beta \in A_{\alpha, n} \cap A_{\alpha', n}$ の場合は $f_\beta(\alpha) = f_\beta(\alpha') = n$ ですが、$f_\beta$ は単射なので不可能です。
2. *1 つのコラムでは、$\omega_1$ のほぼすべてをカバーしています*。固定 $\alpha$、$\bigcup_n A_{\alpha, n} = \{\beta : \beta > \alpha\}$ の場合、その補数 $\alpha + 1$ は可算です。

プロパティ 2 により、各 $\alpha$ の $\bigcup_n A_{\alpha, n} \in U$。したがって、一部の $A_{\alpha, n}$ は $U$ 内にあります。 $n_\alpha$ をそのような $n$ が最も少ないものとします。マップ $\alpha \mapsto n_\alpha$ は $\omega_1$ から $\omega$ になるため、単射的ではなく、$n_\alpha = n_{\alpha'} = n$ を持つ $\alpha \ne \alpha'$ が存在します。この場合、$A_{\alpha, n}$ と $A_{\alpha', n}$ は両方とも $U$ 内にあり、プロパティ 1 によって互いに素になります。これは不可能です。
:::

::: figure fig:club-ulam-matrix {fig=f3-club-ulam-matrix width=0.8}
Ulam マトリックス: $n \in \omega$ ごとに行、$\alpha < \omega_1$ ごとに 1 列。 1 行のセット $A_{\alpha, n}$ はペアごとに素です。 1 列のセットはすべての $\beta > \alpha$ をカバーします。 $U$ が各列から 1 つのセットをカラーで選択した場合、選択肢のうち 2 つが 1 つの行に表示されます。
:::

したがって、$\omega_1$ のクラブ フィルターはウルトラフィルターではありません。@thm:club-club-filter による可算交差の下で閉じられており、可算セットは含まれていません。ウラム行列がさらに証明しています。固定 $\alpha$ の場合、共用体 $\bigcup_n A_{\alpha, n}$ にはテールが含まれるため、固定され、セクション 9.5 までに一部の $A_{\alpha, n}$ が固定になります。最小の $n$ を $n_\alpha$ とします。 @prop:cho-countable-union では、$\omega_1$ は可算集合の可算和集合ではないため、数え切れないほど多くの $\alpha$ が同じ $n_\alpha$ を持ちます。それらのセット $A_{\alpha, n}$ はペアごとに素であり、静止しています。したがって、$\omega_1$ は、$\aleph_1$ のペアごとに素な定常集合と残りの集合の和集合です。

同じ証明は、$f_\beta : \beta \to \lambda$ (@exr:club-ulam) を注入して、$\omega_1$ の代わりに各後続の枢機卿 $\lambda^+$ に対しても機能します。 $\kappa$ セットよりも少ない集合の下で閉じられた非主限外フィルターを保持する不可算基数 $\kappa$ は *測定可能* と呼ばれます。ウラムの定理は、$\omega_1$ は測定できないことを示しており、@exr:club-ulam は各後継基数について同じことを示しています。

::: check chk:club-ulam
1. $\omega_1 \setminus A$ が可算であれば $\mu(A) = 1$、不可であれば $\mu(A) = 0$ とします。 @thm:club-ulam のどのプロパティが失敗しますか?
2. $\bigcup_n A_{5, n}$ の $\beta$ はどれですか?一部の $n$ に対して $A_{5, n}$ を空にすることはできますか?
3. 証明では選択公理がどこで使用されますか?
:::
