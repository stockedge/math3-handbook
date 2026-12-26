---
title: アクセスできない枢機卿
---

サイズ $\aleph_0$ のセットにはステージを越える範囲があるため、ステージ $V_{\omega + \omega}$ は交換に失敗します。ステージ $V_\kappa$ は、その中のセットが小さく、$\kappa$ より少ないステップで $\kappa$ に到達できない場合、置換中に閉じられます。これらの特性を持つ枢機卿は、アクセス不可能な枢機卿です。

::: definition def:cum-inaccessible (アクセスできない枢機卿)
基数 $\kappa$ は、数えられない、正規 (@def:cof-regular) であり、強力な制限 (@def:cof-strong-limit) である場合、**アクセス不可能な基数**です: 各基数 $\mu < \kappa$ の $2^\mu < \kappa$。
:::

::: lean def:cum-inaccessible
:::

基数 $\aleph_0$ は規則的で強力な制限ですが、可算です。定義ではさらに多くのことが求められます。一般化された連続体仮説では、無限 $\mu$ ごとに $2^\mu = \mu^+$ となるため、すべての極限基数は強力な極限になります。これがなければ、通常であり、制限はあるものの、おそらく強い制限ではない不可算基数は、*弱アクセス不可能*と呼ばれます。

*アクセス不可の下のステージは小さいです。* $\kappa$ をアクセス不可にします。 $\alpha$ の帰納法により、各 $\alpha < \kappa$ に対する $|V_\alpha| < \kappa$ が示されます。 $\alpha = 0$ の場合、ステージは空です。 $|V_\alpha| = \mu < \kappa$ の場合、$\kappa$ は強力な制限であるため、$|V_{\alpha + 1}| = 2^\mu < \kappa$ になります。 $\alpha < \kappa$ が制限である場合、$V_\alpha$ は、それぞれのサイズが $\kappa$ より小さい $|\alpha| < \kappa$ セットの和集合です。サイズには $\kappa$ (@lem:cof-bounded) よりも小さい上限があるため、ユニオンのサイズは $\kappa$ より @thm:crd-union-bound 小さいことになります。各 $x \in V_\kappa$ は、$\alpha < \kappa$ を含むいくつかの $V_\alpha$ に含まれるため、$x \subseteq V_\alpha$ と $|x| < \kappa$ になります。最後に、$V_\kappa$ は、$\kappa$ より小さいサイズの $\kappa$ セットの結合であり、$\kappa$ が含まれるため、$|V_\kappa| = \kappa$ になります。

::: theorem thm:cum-inaccessible-model (ゼルメロのモデル)
$\kappa$ がアクセスできない基数である場合、$V_\kappa$ は ZFC のモデルです。
:::

::: proof
$\kappa$ は $\omega$ を超える極限順序であるため、@prop:cum-zermelo-model は置換を除くすべての公理を与えます。 $x \in V_\kappa$ とし、$F$ を、式が $V_\kappa$ で定義する $x$ から $V_\kappa$ への関数とします。 $F$の範囲は$V$に置き換えて設定しており、$V_\kappa$にあることを示します。それぞれの $y \in x$ を $\alpha_y = \operatorname{rank}(F(y)) < \kappa$ とします。上で示したように、$|x| < \kappa$。 $\kappa$ は正規 (@lem:cof-bounded) であるため、$\kappa$ より下の $\kappa$ 未満の順序数のセットは $\kappa$ より下に制限されます。したがって、各 $y \in x$ には $\beta < \kappa$ と $\alpha_y < \beta$ があります。したがって、$F$ の範囲は $V_\beta$ のサブセットであり、$V_{\beta + 1} \subseteq V_\kappa$ のメンバーです。
:::

@fig:cum-inaccessible に画像が表示されます。 $\kappa$ の下の宇宙は全体の小さなコピー、つまりセットである ZFC のモデルです。これにはコストがかかります。

::: figure fig:cum-inaccessible {fig=f3-cum-inaccessible width=0.75}
宇宙はアクセス不可能な枢機卿$\kappa$で途切れた。カラーの部品 $V_\kappa$ は ZFC のモデルです。 $\alpha < \kappa$ を含む各ステージ $V_\alpha$ のメンバーは $\kappa$ よりも少ないため、$V_\kappa$ のセットはレベル $\kappa$ に到達しません。
:::

*ZFC が一貫している場合、ZFC はアクセスできない基数が存在することを証明しません。* ZFC がアクセスできない $\kappa$ が存在することを証明するとします。次に、ZFC は、@thm:cum-inaccessible-model によって、集合 $V_\kappa$ が ZFC のモデルであることを証明します。モデルを伴う理論は一貫しており、ZFC もこの事実を証明しています。したがって、ZFC は独自の一貫性を証明します。ゲーデルの第 2 不完全性定理 (@thm:inc-second) により、ZFC は矛盾します。したがって、一貫した ZFC は、アクセスできない基数が存在することを証明するものではありません。

ZFC が存在する場合、アクセスできない基数は存在しないというステートメントも ZFC と一致します。 ZFC のモデルにアクセスできない基数がない場合、作業は完了です。それ以外の場合は、$\kappa$ を最もアクセス不可能な基数にします。次に、$V_\kappa$ にはそのメンバーのすべてのサブセットが含まれるため、$\kappa$ より下の累乗集合と共ファイナリティが正しく計算されます。したがって、$V_\kappa$ は、アクセスできない枢機卿が存在しない ZFC のモデルです。 「アクセスできない基数が存在する」という記述は、F9 が ZFC のモデルの中で再び出会う *大きな基数* の最初の公理です。

::: check chk:cum-inaccessible
1. $\aleph_\omega$ にアクセスできないのはなぜですか? $\aleph_1$ にアクセスできないのはなぜですか?
2. $\kappa$ にアクセスできない場合、$\mathbb{R}$ は $V_\kappa$ のメンバーですか? $V_{\omega + \omega}$ですか？
3. $\kappa$ が正規であるという @thm:cum-inaccessible-model の証明はどこで使用されますか? $\kappa$ が強力な制限であることはどこで使用されますか?
:::
