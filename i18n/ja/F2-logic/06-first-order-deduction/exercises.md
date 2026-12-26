---
title: 演習
---

::: exercise exr:fnd-derive-basic {level=1}
各主張の導出を与え、${\forall}\mathrm{I}$ と ${\exists}\mathrm{E}$ の各ステップの条件を確認します。

1. $\forall x \, (P(x) \wedge Q(x)) \vdash \forall x \, P(x) \wedge \forall x \, Q(x)$
2. $\forall x \, P(x) \wedge \forall x \, Q(x) \vdash \forall x \, (P(x) \wedge Q(x))$
3. $\exists x \, P(x) \vee \exists x \, Q(x) \vdash \exists x \, (P(x) \vee Q(x))$
4. $\forall x \, (P(x) \to Q(c)) \vdash \exists x \, P(x) \to Q(c)$
:::

::: exercise exr:fnd-find-fault {level=1}
以下の各木は条件を破ります。ステップと条件を見つけて、結論ではなく未解決の仮定を満たす構造と割り当てを与えます。

1. $\forall x \, \exists y \, R(x, y)$ から、用語 $y$ を含むルール ${\forall}\mathrm{E}$ により、$\exists y \, R(y, y)$ が得られます。
2. $[x = c]^1$ という仮定から、ルール ${\forall}\mathrm{I}$ は $\forall x \, (x = c)$ を与え、次に ${\to}\mathrm{I}^1$ は $x = c \to \forall x \, (x = c)$ を与え、${\forall}\mathrm{I}$ は $\forall x \, (x = c \to \forall x \, (x = c))$ を与えます。
3. $\forall x \, (P(x) \vee Q(x))$ から、ルール ${\forall}\mathrm{E}$ により $P(x) \vee Q(x)$ が得られます。 $[P(x)]^1$、${\forall}\mathrm{I}$、${\vee}\mathrm{I}$ が $\forall x \, P(x) \vee \forall x \, Q(x)$ を与える場合、$[Q(x)]^2$ の場合も同様で、${\vee}\mathrm{E}^{1,2}$ は $\forall x \, P(x) \vee \forall x \, Q(x)$ と結論付けます。
:::

::: exercise exr:fnd-exists-forall {level=1}
$\vdash \exists x \, (x = x)$ と $\forall x \, \forall y \, R(x, y) \vdash \exists x \, \exists y \, R(y, x)$ を導出します。それぞれの主張について、宇宙は空ではないという事実を利用するステップを示し、空の宇宙に対してその主張がなぜ誤りであるかを述べてください。
:::

::: exercise exr:fnd-equality-basic {level=1}
各請求項を導出し、${=}\mathrm{E}$ の各ステップの式 $\varphi$ を与えます。

1. $\forall x \, (f(x) = x) \vdash f(f(c)) = c$
2. $P(c), \forall x \, (P(x) \to x = e) \vdash c = e$
3. $\vdash \forall x \, \forall y \, (x = y \to y = x)$
:::

::: exercise exr:fnd-negation-laws {level=2}
RAA を使用せずに、@prop:fnd-quantifier-negation のパート 2 と 4 を派生します。次に、RAA を使用しない場合は $\forall x \, \varphi \vdash \neg \exists x \, \neg \varphi$ を、RAA を使用する場合は $\neg \exists x \, \neg \varphi \vdash \forall x \, \varphi$ を導出します。
:::

::: exercise exr:fnd-exists-monotone {level=2}
$\vdash \forall x \, (\varphi \to \psi) \to (\forall x \, \varphi \to \forall x \, \psi)$ と $\vdash \forall x \, (\varphi \to \psi) \to (\exists x \, \varphi \to \exists x \, \psi)$ を導出します。次に、$(\exists x \, P(x) \to \exists x \, Q(x)) \to \forall x \, (P(x) \to Q(x))$ の対抗モデルを与えます。
:::

::: exercise exr:fnd-equality-rules {level=2}
$\varphi$ の $x$ を $t$ と $u$ に置き換えることができます。

1. $t = u \vdash \varphi[t/x] \leftrightarrow \varphi[u/x]$を導き出します。
2. $\exists x \, \forall y \, (y = x) \vdash \forall x \, \forall y \, (x = y)$を導き出します。
3. $\forall x \, \forall y \, (f(x) = f(y) \to x = y), \ f(c) = f(e) \vdash c = e$を導き出します。
:::

::: exercise exr:fnd-countermodel {level=2}
派生が存在しないことを対抗モデルによって示します。

1. 自然数を宇宙とし、@fig:fnd-exchange以外の構造を持つ$\nvdash \forall y \, \exists x \, R(x, y) \to \exists x \, \forall y \, R(x, y)$。
2. $\nvdash \forall x \, (P(x) \vee Q(x)) \to \forall x \, P(x) \vee \forall x \, Q(x)$
3. $\nvdash \exists x \, P(x) \to \forall x \, P(x)$
4. $\nvdash \forall x \, \exists y \, (f(y) = x) \to \forall x \, \forall y \, (f(x) = f(y) \to x = y)$
:::

::: exercise exr:fnd-inverse-unique {level=2}
チェーン $y = y \cdot e = y \cdot (x \cdot z) = (y \cdot x) \cdot z = e \cdot z = z$ に従って、$\mathrm{G1}, \mathrm{G2} \vdash \forall x \, \forall y \, \forall z \, ((y \cdot x = e \wedge x \cdot z = e) \to y = z)$ を導出します。 ${=}\mathrm{E}$ の各ステップの式 $\varphi$ を与えます。 G1、G2、G3 のどれが派生で使用されませんか?
:::

::: exercise exr:fnd-prenex-derive {level=2}
$x$ を $\psi$ で自由でない変数とする。両方向のクレームを導き出し、どの方向に RAA が必要かを示します。

1. $\forall x \, \varphi \wedge \psi \vdash \forall x \, (\varphi \wedge \psi)$
2. $\exists x \, \varphi \to \psi \vdash \forall x \, (\varphi \to \psi)$
3. $\psi \to \exists x \, \varphi \vdash \exists x \, (\psi \to \varphi)$

@lem:fol-prenex-rulesの手順と比較してください。
:::

::: exercise exr:fnd-compute {level=2 compute=true}
@prop:fnd-quantifier-negation、@prop:fnd-exchange、@prop:fnd-group-identityのパート3の導出を@sec:fnd-checkingのテキスト形式で記述し、examples/F2/ndの`CheckFO`で確認します。次に、導出のために @prop:fnd-check の数値 $q$ を計算する関数を作成します。条件が崩れるように導出ごとに 1 つの変数を変更し、チェッカーのメッセージを読み取ります。
:::

::: exercise exr:fnd-soundness-rules {level=3}
@thm:fnd-soundness の証明という意味で、どのルールが真実を保つかを決定します。それを証明するか、反例を挙げてください。

1. $\varphi$ では発生しない $y$ に対して、$\forall x \, \varphi$ から $\forall y \, \varphi[y/x]$ を推測します。
2. 新しい変数を含む ${\exists}\mathrm{E}$: $\exists x \, \varphi$ と $[\varphi[y/x]]$ からの $\psi$ の派生から、$\psi$ を推測します。ここで、$y$ は、$\varphi$ の $x$ の代わりに使用できますが、$\psi$、$\exists x \, \varphi$、または 2 番目の前提の別の未解決の仮定では自由ではありません。
3. $\psi$ の条件のない ${\exists}\mathrm{E}$: $x$ は、2 番目の前提の別の開いた仮定ではフリーではなく、$\psi$ ではフリーになる可能性があります。
:::

::: exercise exr:fnd-deduction-free {level=3}
数式のセット $\Gamma$ の場合、$\Gamma^{\forall}$ をそのメンバーのユニバーサル クロージャのセットとし、$\Gamma^{\forall} \vdash \varphi$ の場合は $\Gamma \vdash_{\mathrm{G}} \varphi$ と書きます。これは、各仮定をその普遍的閉包として読み取ります。

1. $P(x) \vdash_{\mathrm{G}} \forall x \, P(x)$ と $\nvdash_{\mathrm{G}} P(x) \to \forall x \, P(x)$ を表示します。したがって、$\vdash_{\mathrm{G}}$ では演繹定理は成り立ちません。
2. 各文 $\sigma$ について、$\Gamma \vdash_{\mathrm{G}} \sigma \to \varphi$ の場合に限り、$\Gamma \cup \{\sigma\} \vdash_{\mathrm{G}} \varphi$ であることを証明します。
3. 証明: $\Gamma \vdash_{\mathrm{G}} \varphi$ の場合、すべての代入で $\Gamma$ の各メンバーを満たす各構造は、すべての代入で $\varphi$ を満たす。
:::

::: exercise exr:fnd-renaming {level=3}
1. @prop:fnd-renamingを証明してください。
2. 証明: $\vdash \varphi \leftrightarrow \psi$ の場合、$\vdash \forall x \, \varphi \leftrightarrow \forall x \, \psi$ と $\vdash \exists x \, \varphi \leftrightarrow \exists x \, \psi$。
3. 数式の帰納法により、@prop:fol-renaming のように数式内のバインドされた変数の名前を変更すると、$\vdash \varphi \leftrightarrow \varphi'$ を含む数式 $\varphi'$ が得られると結論付けます。
:::

::: exercise exr:fnd-drinker-intuitionistic {level=3}
直感的な一次導出では RAA を使用しません。言語 $\{D\}$ の *クリプキ モデル* には、ワールド $w_0 \leq w_1$、ドメイン $\{a\}$ の $w_0$ と $w_1$ の $\{a, b\}$、アトミック ファクト $D(a)$ の $w_0$ と $w_1$ があり、他にはありません。強制法は次のように定義されます。 $D(d)$ が $w$ で事実である場合、ワールド $w$ は $D(d)$ ($w \Vdash D(d)$ と書かれます) を強制法します。 $\varphi$ を強制法する各 $w' \geq w$ が $\psi$ を強制法する場合、$\varphi \to \psi$ を強制法します。 $w'$ のドメイン内の各 $d$ に対して各 $w' \geq w$ が $\varphi(d)$ を強制法する場合、$\forall y \, \varphi$ を強制法します。独自のドメイン内の一部の $d$ に対して $\varphi(d)$ を強制法する場合、$\exists x \, \varphi$ を強制法します。直観主義的論理に関する本は、直観主義的な導出を持つ文が各クリプキ モデルの各世界で強制法されることを証明しています。これを与えられたものとして受け取ります。 $w_0$ が飲酒者の式を強制法しないため、直観的な導出がないことを示します。 $w_0$ は $\neg \neg \exists x \, (D(x) \to \forall y \, D(y))$ を強制法しますか?
:::

::: exercise exr:fnd-hilbert {level=3}
1 次論理のヒルベルト システムには、$\to$、$\bot$、$\forall$、および $=$ で構築された式があります。その公理は、これらの式の @def:pnd-hilbert-system の H1、H2、および H3 と、さらに 4 つです。 (Q1)は、$\varphi$の$x$の代替可能な$t$の$\forall x \, \varphi \to \varphi[t/x]$です。 (Q2) $\psi$では空いていない$x$の$\forall x \, (\psi \to \varphi) \to (\psi \to \forall x \, \varphi)$です。 (E1) は $x = x$、(E2) は $\varphi$ の $z$ の代わりとなる $x$ および $y$ の $x = y \to (\varphi[x/z] \to \varphi[y/z])$ です。その 2 つのルールは、手口と一般化であり、条件なしで $\varphi$ から $\forall x \, \varphi$ を推論します。

1. 自然演繹で各公理を導き出します。
2. 証明: $\vdash_{\mathrm{H}} \varphi$ の場合、$\vdash \varphi$。
3. $P(x) \vdash_{\mathrm{H}} \forall x \, P(x)$ と $P(x) \nvdash \forall x \, P(x)$ を表示します。
4. $\vdash_{\mathrm{H}}$ の演繹定理を次の形式で証明します。文 $\sigma$ に対して $\Gamma \cup \{\sigma\} \vdash_{\mathrm{H}} \varphi$ の場合、$\Gamma \vdash_{\mathrm{H}} \sigma \to \varphi$。
:::

::: exercise exr:fnd-gentzen {level=4 source=gentzen1935}
[@gentzen1935] の計算では、自由変数と束縛変数は、$a, b, \dots$ および $x, y, \dots$ と書かれた 2 つの互いに素なリストから取得されます。この計算の変形例を考えてみましょう。${\forall}\mathrm{I}$ は、$\varphi$ から $\forall x \, \varphi[x/a]$ を推論します。ここで、固有変数 $a$ は、$\forall x \, \varphi[x/a]$ または前提条件の開いた仮定では発生せず、${\exists}\mathrm{E}$ も同様に変化します。

1. バリアントの ${\forall}\mathrm{I}$ および ${\exists}\mathrm{E}$ の各ステップが、@prop:fnd-renaming を使用した微積分の数ステップで置き換えられることを示します。
2. 文の計算における $\Gamma \vdash \sigma$ が、バリアントでも同じ主張を暗示していることを示します。
3. 導出内の各式が、結論または未解決の仮定の部分式 $\chi$ のインスタンス $\chi[t_1/x_1, \dots]$ である場合、導出には部分式のプロパティがあります。 @prop:fnd-exchange の派生にはプロパティがあり、@fig:fnd-drinker の派生にはプロパティがないことを確認してください。
:::

::: exercise exr:fnd-vandalen {level=4 source=vandalen2013}
等しいかどうかのルールを [@vandalen2013] のルールと比較します。原子式 $\varphi$ の場合のみ、${=}\mathrm{E}_{\mathrm{at}}$ を ${=}\mathrm{E}$ とします。 ${=}\mathrm{I}$ と ${=}\mathrm{E}_{\mathrm{at}}$ が、この章の他のルールに従って、${=}\mathrm{E}$ の各インスタンスを導出することを証明します。 $\varphi$ で帰納法を使用し、量化子で @prop:fnd-renaming を使用して、$t$ と $u$ をキャプチャしないようにします。
:::
