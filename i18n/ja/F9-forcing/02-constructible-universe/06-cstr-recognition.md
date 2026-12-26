---
title: セットはどのようにしてそれが舞台であることを認識するのか
---

可算推移集合 $M$ が与えられ、それがステージ $L_\delta$ の 1 つであるかどうかを知りたいとします。外から各ステージと比較することができました。 $M$ 自身の要素を調べて、それ自体で実行できるテストはありますか?右集合では真であり、他のすべての推移集合では偽である文がそのようなテストになります。

第 3 章にはそれが必要です。そこでは、大きなステージの小さなサブモデルを取得し、それを折りたたみます。結果は推移的なセットであり、その中でどの文が真であるかだけがわかります。このことから、小さな $\delta$ を持つステージ $L_\delta$ であると結論付ける必要があります。

## 文σ

@prop:cstr-l-absolute により、累乗集合公理を持たない ZF の有限多くの公理 $\Lambda_L$ は、推移クラスで関数 $\alpha \mapsto L_\alpha$ を正しくするのに十分です。文をきっぱり修正します
$$ \sigma = \text{(the conjunction of a finite list } \Lambda_\sigma) \wedge (\mathbf{V} = \mathbf{L}) . $$ {#eq:cstr-シグマ}
リスト $\Lambda_\sigma$ は、$\Lambda_L$、無限の公理、集合 $\omega$ を与える分離の公理、および最大の順順序数が存在しないことを証明する有限個の公理で構成されます。このためには、各 $\alpha$ の順序数 $\alpha \cup \{\alpha\}$ を指定する必要があります。また、セクション 3.2 の $\mathbf{L}$ の次数の再帰に必要な有限個の公理を $\Lambda_\sigma$ に組み込みました。これらはすべて ZF の公理であり、べき集合の公理ではありません。このような公理がリストにさらにある場合でも、このセクションの証明は同じままです。

このボリュームの残りの部分全体では、同じ $\sigma$ を使用します。書き出す必要はありません。必要なのは、ステージが正しく計算されていること、最大の順序数がないこと、各セットがステージ内にあること、という 3 つのことだけです。

::: theorem thm:cstr-recognition (ステージの認識)
1. $\sigma$ という文は $\mathbf{L}$ で true になります。これは、べき乗集合公理を持たない ZF の有限個の公理と $\mathbf{V} = \mathbf{L}$ の結合です。
2. $M$ が推移集合で、$M$ で $\sigma$ が true の場合、順序数 $\delta = M \cap \mathbf{Ord}$ の $M = L_\delta$、および $\delta$ は $\delta > \omega$ の極限順序数になります。
:::

::: proof
*パート 1.* $\Lambda_\sigma$ の公理は、@thm:cstr-zf による $\mathbf{L}$ で真であり、$\mathbf{V} = \mathbf{L}$ は、@thm:cstr-minimal による $\mathbf{L}$ で真です。

*パート 2.* $M$ は推移的であるため、$M$ の順序数は順序数の初期セグメントを形成するため、$\delta = M \cap \mathbf{Ord}$ は順序数です。無限の公理と分離の公理は $M$ で真であるため、@prop:absm-axiom-tests のパート 7 と同様に $\omega \in M$ になります。つまり$\delta > \omega$。 $\alpha \in M$ の場合、$M$ には、$M$ が $\alpha \cup \{\alpha\}$ を呼び出すセットが含まれます。この概念は絶対的なものなので、$\alpha + 1 \in M$です。したがって、$\delta$ は極限順序数です。

*$L_\delta \subseteq M$.* $\alpha < \delta$ にしましょう。次に、$\alpha \in M$、$L_\alpha \in M$ by @prop:cstr-l-absolute。 $M$ は推移的であるため、$L_\alpha \subseteq M$ になります。すべての $\alpha < \delta$ の結合は $L_\delta$ です。

*$M \subseteq L_\delta$.* $x \in M$ にしましょう。 $\mathbf{V} = \mathbf{L}$ という文は $M$ で true になります。したがって、「$x \in L_\alpha$」が $M$ で true となるような順序数 $\alpha \in M$ が存在します。 $L_\alpha^M = L_\alpha$ とすると、$x \in L_\alpha$、$\alpha < \delta$ となります。
:::

@fig:cstr-recognition は、証明の 2 つの包含を示します。

::: figure fig:cstr-recognition {fig=f9-cstr-recognition width=0.95}
$\sigma$ が true である推移集合 $M$ と、同じ順序数を持つステージ $L_\delta$。 $\alpha < \delta$ の場合、セット $L_\alpha$ は $M$ にあるため、$L_\delta \subseteq M$ になります。それぞれの $x \in M$ は、$\alpha \in M$ を含むいくつかの $L_\alpha$ に含まれるため、$M \subseteq L_\delta$ になります。
:::

この定理は推移集合に関するものです。ステージ $L_\delta$ には、$\sigma$ も true である同型コピーが多数あり、他には推移的ではありません。崩壊によって十分に根拠のあるコピーが推移的になるため、これは損失ではありません。

パート 2 では、制限 $\delta$ を持つ各 $L_\delta$ で $\sigma$ が真であるとは述べていません。 $L_\omega$ では、無限大が false になります。どの $\delta$ が真実ですか?

::: proposition prop:cstr-l-kappa (σ が真となる段階)
1. 各順序数 $\alpha$ には、$\sigma$ が $L_\delta$ で真となるような限界順序数 $\delta > \alpha$ があります。
2. $\kappa$ を通常の不可算基数とします。したがって、べき乗集合公理を持たない ZF の各公理は $L_\kappa$ で真となり、$\mathbf{V} = \mathbf{L}$ も同様になります。したがって、$\sigma$ は $L_\kappa$ で true になります。
:::

::: proof
*パート 1.* $\theta = \mathbf{Ord}$ には @lem:cstr-reflection を使用し、式 $\sigma$ を使用します。 $\sigma^{L_\delta}$ が $\sigma^{\mathbf{L}}$ と同等であり、$\sigma^{\mathbf{L}}$ が true となるような制限 $\delta > \alpha$ を与えます。

*パート 2.* $L_\kappa$ は推移的であり、$\kappa$ は $\omega$ より大きい極限順順序数です。拡張性、基礎、ペアリング、結合、無限は、@thm:cstr-zf のように、順序数が $\kappa$ より下であることが証明されます。分離の証明には、$L_\beta$ が $L_\kappa$ の指定された式を反映するような $\beta < \kappa$ が必要です。 $\theta = \kappa$の@lem:cstr-reflectionです。

置換として $A, \bar{p} \in L_\kappa$ とし、各 $x \in A$ に $\psi^{L_\kappa}(x, y, \bar{p})$ を持つ $y \in L_\kappa$ が 1 つだけあると仮定します。 $s(x) < \kappa$ を $y \in L_\gamma$ を持つ最小の $\gamma$ とします。一部の $\alpha < \kappa$ には $A \subseteq L_\alpha$ があるため、$|A| \le |L_\alpha| < \kappa$ になります。 $\kappa$ は正規であるため、順序数 $s(x)$ には上限 $\gamma < \kappa$ があります。したがって、セット $L_\gamma \in L_\kappa$ にはすべての値 $y$ が含まれます。

これで、べき集合公理を持たない ZF の公理が $L_\kappa$ で真であることがわかりました。したがって、@prop:cstr-l-absolute は $M = L_\kappa$ に使用できます。各 $x \in L_\kappa$ は $\alpha < \kappa$ を持ついくつかの $L_\alpha$ 内にあり、「$x \in L_\alpha$」は $L_\kappa$ 内で true になります。 $L_\kappa$の$\mathbf{V} = \mathbf{L}$です。
:::

パート 2 の証明は ZF で機能します。選択公理がなければ、通常の不可算基数が存在することは分からないかもしれませんが、パート 1 では常に、指定された各順順序数以上の段階が与えられます。

::: example ex:cstr-omega-one (ステージ $L_{\omega_1}$)
ZFCでは枢軸$\omega_1$がレギュラー。したがって、$\sigma$ は $L_{\omega_1}$ では true ですが、そこではべき乗集合の公理が false になる可能性があります。 $\mathbf{V} = \mathbf{L}$ の場合、それは false です。@exr:cstr-h-omega-one が示すように、$\omega$ の構成可能な各サブセットは $\omega_1$ の前に表示され、数え切れないほど多く存在します。 $L_{\omega_1}$ のセットは可算 $L_\alpha$ のサブセットであるため、$L_{\omega_1}$ の要素にはこれらすべてのサブセットが含まれません。

レーヴェンハイムとスコレムの下方定理により、$L_{\omega_1}$ は可算サブモデル $X \preccurlyeq L_{\omega_1}$ を持ちます。その崩壊は、$\sigma$ が true である可算推移集合です。したがって、@thm:cstr-recognition により、可算極限順順序数 $\delta$ の崩壊は $L_\delta$ になります。このようにして、$\sigma$ が true である可算ステージを見つけますが、そこでは何も計算しませんでした。セクション 3.3 は、この引数を $\mathbf{L}$ のメイン ツールに変えます。
:::

::: check chk:cstr-recognition
1. $L_{\omega + 1}$ で $\sigma$ は真ですか? $L_{\omega_1 + 1}$では本当ですか？
2. $M$ を、$\Lambda_\sigma$ が true、$\mathbf{V} = \mathbf{L}$ が false である推移的なセットとする。 @thm:cstr-recognition の証明は、$M$ と $L_\delta$ について何を示していますか?
3. @prop:cstr-l-kappa のパート 2 の証明では、$\kappa$ が不可算であることがどこで使用されていますか?
4. $\kappa$ を正規かつ不可算とします。 $L_\kappa$はZFのモデルですか？
:::
