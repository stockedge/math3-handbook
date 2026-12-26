---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:fnd-forall
1. $[\forall x \, P(x)]^1$ と仮定します。 ${\forall}\mathrm{E}$ と $f(c)$ という用語は $P(f(c))$ を示し、${\to}\mathrm{I}^1$ はクレームを示します。 $f(c)$ という用語には変数がないため、置換可能です。
2. はい、$\forall x \, R(x, x)$ からの派生です。 ${\forall}\mathrm{E}$ は $y$ という用語を使用し、オープン仮定では $y$ は自由ではないため、$y$ 上の ${\forall}\mathrm{I}$ が許可されます。
3. $y$ という用語は、$\exists y \, R(x, y)$ の $x$ の代わりに使用できません。 $R$ が $<$ として読み取られる $\mathbb{N}$ では、仮定は true であり、$\exists y \, (y < y)$ は false です。
:::

::: answer chk:fnd-exists
1. $\exists x \, R(x, c)$ の場合: $\varphi = R(x, c)$ および $t = c$。 $\exists x \, R(x, x)$ の場合: $\varphi = R(x, x)$ および $t = c$。両方とも、$\varphi[c/x] = R(c, c)$。
2. $[\forall y \, R(x, y)]^1$ を前提として ${\exists}\mathrm{E}$ を使用します。 ${\forall}\mathrm{E}$ と $x$ の組み合わせは $R(x, x)$ となり、${\exists}\mathrm{I}$ と $\varphi = R(x, x)$ および $t = x$ の組み合わせは $\exists x \, R(x, x)$ になります。その中で $x$ は拘束されており、マイナー導出には他に未解決の仮定がありません。
3. いいえ。${\exists}\mathrm{E}$ が放電するという前提は、$P(z) \wedge Q(z)$ ではなく、$\varphi$ 自体、ここでは $P(x) \wedge Q(x)$ です。 $z$ を使用するには、まず @prop:fnd-renaming によって $\exists z \, (P(z) \wedge Q(z))$ を導出します。
:::

::: answer chk:fnd-equality
1. ${=}\mathrm{I}$ は $f(f(x)) = f(f(x))$ を与えます。 ${=}\mathrm{E}$ と $x = y$、式 $f(f(x)) = f(f(z))$、マーカー $z$ を組み合わせると、$f(f(x)) = f(f(y))$ が得られます。 2 番目のクレームの場合、@prop:fnd-equality-derived のパート 2 は $t = v$ を与え、パート 1 は $v = t$ を与えます。
2. マーカー $z$ の場合: $R(x, z)$ は $R(x, y)$ を与え、$R(z, z)$ は $R(y, y)$ を与えます。式 $R(z, x)$ では、代わりに $R(y, x)$ が得られます。
3. ${=}\mathrm{I}$ は $x = x$ を与えます。 ${\exists}\mathrm{I}$ と $\varphi = (x = y)$、および $y$ の用語 $x$ は $\exists y \, (x = y)$ を与え、$x$ の ${\forall}\mathrm{I}$ は未解決の仮定なしで主張を与えます。
:::

::: answer chk:fnd-practice
1. $x$ という用語を 2 回含む ${\forall}\mathrm{E}$ は $R(x, x)$ を与え、${\forall}\mathrm{I}$ は $\forall x \, R(x, x)$ を与えます。 2 番目のクレームの場合、${\exists}\mathrm{E}$ と $[R(x, x)]^1$: ${\exists}\mathrm{I}$ と $\varphi = R(x, y)$、および $y$ に対する項 $x$ は $\exists y \, R(x, y)$ を与え、${\exists}\mathrm{I}$ と項 $x$ は $\exists x \, \exists y \, R(x, y)$ を与えます。
2. $\mathrm{RAA}^1$ は ${\forall}\mathrm{I}$ を超えており、$\neg \varphi$ を放電します。したがって、$\neg \varphi$ は ${\forall}\mathrm{I}$ の前提内でオープンではなく、唯一存在するオープンな前提は、$x$ がバインドされている $\neg \exists x \, \neg \varphi$ です。
3. 新しい公理は、${\forall}\mathrm{E}$ の 1 ステップによって $y \cdot e = y$ を与え、ステップ ${\wedge}\mathrm{E}$ は消えます。残りは同じです。
:::

::: answer chk:fnd-soundness
1. 最後のステップ: 帰納仮説は、証人 $a$ に対して $s(x \mid a)$ の下で $P(x)$ を与えます。また、$x$ は $P(x)$ 内で自由であるため、一致補題はこれを $s$ に伝えません。 $P = \{0\}$ および $s(x) = 1$ では、$\exists x \, P(x)$ の仮定が成り立ち、$P(x)$ は失敗します。
2. 宇宙 $\{0, 1\}$、$P = \{0\}$、$s(x) = 1$。
3. 置換補題には置換可能な項が必要です。条件がないと、@sec:fnd-equality の例では真の前提と偽の結論 $\forall y \, P(y)$ が与えられます。
:::

::: answer chk:fnd-theories
1. $\exists x \, \neg P(x)$ と $[\neg P(x)]^1$ の ${\exists}\mathrm{E}$: ${\forall}\mathrm{E}$ は $P(x)$ を与え、${\to}\mathrm{E}$ は $\bot$ を与えます。次に、${\exists}\mathrm{E}^1$ は $\bot$ を結論付けますが、$x$ は空きません。
2. 2 つの要素を含む各構造がモデル (@cor:fnd-consistent-if-model) であるため、これは一貫しています。同じモデルではその文は false であるため、$\forall x \, \forall y \, (x = y)$ は導出されません。
3. $T \vdash \sigma$ の場合、${\to}\mathrm{E}$ と $\neg \sigma$ を組み合わせると $T \cup \{\neg \sigma\} \vdash \bot$ になります。逆に、$\neg \sigma$ という文に対する @thm:fnd-deduction は $T \vdash \neg \sigma \to \bot$ を与え、RAA は $T \vdash \sigma$ を与えます。
:::

::: answer chk:fnd-checking
1. `(allI {∀y ∃x R(x, y)} (exE 1 {∃x R(x, y)} (hyp 0 {∃x ∀y R(x, y)}) (exI {∃x R(x, y)} (allE {R(x, y)} (hyp 1 {∀y R(x, y)})))))`
2. リーフに到達する前のルート: `nd: exE on x breaks the eigenvariable condition: x is free in the conclusion P(x)`。
3. $P(x)$ および $P(y)$ の場合、用語 $y$。 $R(x, x)$ と $R(c, y)$ の場合、用語はありません。$x$ の 2 つの場所には、$c$ と $y$ が必要です。
:::

## 演習

::: solution exr:fnd-derive-basic
1. 仮定から、$x$ および ${\wedge}\mathrm{E}$ という用語を含む ${\forall}\mathrm{E}$ は $P(x)$ を与え、${\forall}\mathrm{I}$ は $\forall x \, P(x)$ を与えます。 $Q$ も同様で、${\wedge}\mathrm{I}$ がそれに加わります。オープンな仮定は文です。
2. 前提が文であるため、${\wedge}\mathrm{E}$ と ${\forall}\mathrm{E}$ は $P(x)$ と $Q(x)$ を与え、${\wedge}\mathrm{I}$ は $P(x) \wedge Q(x)$ を与え、${\forall}\mathrm{I}$ が適用されます。
3. ${\vee}\mathrm{E}$前提。最初のケースでは、${\exists}\mathrm{E}$ と $[P(x)]^2$: ${\vee}\mathrm{I}$ は $P(x) \vee Q(x)$ を与え、${\exists}\mathrm{I}$ と項 $x$ は $\exists x \, (P(x) \vee Q(x))$ を与え、そこに $x$ がバインドされます。 2番目のケースも同様です。
4. $[\exists x \, P(x)]^1$ を仮定し、${\exists}\mathrm{E}$ を $[P(x)]^2$ とともに使用すると、${\forall}\mathrm{E}$ は $P(x) \to Q(c)$ を与え、${\to}\mathrm{E}$ は $Q(c)$ を与えます。変数 $x$ は、$Q(c)$ または他の未解決の仮定 $\forall x \, (P(x) \to Q(c))$ では自由ではありません。次に${\to}\mathrm{I}^1$。
:::

::: solution exr:fnd-find-fault
1. $y$ という用語は、$\exists y \, R(x, y)$ の $x$ の代わりに使用できません。対抗モデル: $\mathbb{N}$ ($R$ は $<$ と読み取られます)。
2. 最初の ${\forall}\mathrm{I}$: $x = c$ はオープンで、その中の $x$ はフリーです。結論は文です。 $\{0, 1\}$ と $c = 0$、$x = 0$ では false です。
3. 最初のケース $P(x)$ のステップ ${\forall}\mathrm{I}$ はそこで開いています。対抗モデル: $\{0, 1\}$ と $P = \{0\}$ および $Q = \{1\}$。
:::

::: solution exr:fnd-exists-forall
${=}\mathrm{I}$ は $x = x$ を与え、${\exists}\mathrm{I}$ と $x$ という用語は $\exists x \, (x = x)$ を与えます。 2 番目のクレームでは、$z$ という項を 2 回含む ${\forall}\mathrm{E}$ は $R(z, z)$ になります。 ${\exists}\mathrm{I}$ と $\varphi = R(y, z)$、および $y$ の用語 $z$ は $\exists y \, R(y, z)$ を示し、${\exists}\mathrm{I}$ と $\varphi = \exists y \, R(y, x)$ および用語 $z$ の $x$ はクレームを与えます。ここで、$y$ は、$\forall y \, R(x, y)$ の $x$ の代わりに使用できないため、最初の項にすることはできません。どちらの請求項でも、ステップ ${\exists}\mathrm{I}$ は要素として変数を使用します。空の宇宙では、各 $\exists$ 文は偽で、各 $\forall$ 文は真です。
:::

::: solution exr:fnd-equality-basic
1. ${\forall}\mathrm{E}$ と $f(c)$ および $c$ の用語は、$f(f(c)) = f(c)$ および $f(c) = c$ になります。 ${=}\mathrm{E}$ と $f(c) = c$ および $\varphi = (f(f(c)) = x)$ を組み合わせると、$f(f(c)) = c$ になります。
2. ${\forall}\mathrm{E}$ と $c$ および ${\to}\mathrm{E}$ と $P(c)$ は、$c = e$ になります。 ${=}\mathrm{E}$ の手順は必要ありません。
3. $[x = y]^1$ と仮定します。 @prop:fnd-equality-derived のパート 1 は、$\varphi = (z = x)$ を含む $y = x$ を与えます。次に、未解決の仮定なしで、$y$ と $x$ で ${\to}\mathrm{I}^1$ と ${\forall}\mathrm{I}$ を実行します。
:::

::: solution exr:fnd-negation-laws
パート 2: $[\forall x \, \varphi]^1$ を想定し、$[\neg \varphi]^2$ を使用して $\exists x \, \neg \varphi$ で ${\exists}\mathrm{E}$ を使用します。 ${\forall}\mathrm{E}$ は $\varphi$ を与え、${\to}\mathrm{E}$ は $\bot$ を与えます。続いて${\to}\mathrm{I}^1$。パート 4: $[\exists x \, \varphi]^1$ を想定し、${\exists}\mathrm{E}$ を $[\varphi]^2$ とともに使用します。 ${\forall}\mathrm{E}$ は $\neg \varphi$ を与え、${\to}\mathrm{E}$ は $\bot$ を与え、次に ${\to}\mathrm{I}^1$ を与えます。どちらの場合も、$\bot$ には自由変数がなく、もう 1 つの未解決の仮定は $x$ が制限された式です。 $\forall x \, \varphi \vdash \neg \exists x \, \neg \varphi$ は前提を交換したパート 2 です。最後のクレームでは、$[\neg \varphi]^1$ の RAA は、@prop:fnd-quantifier-negation のパート 1 と同様に、$\neg \exists x \, \neg \varphi$ から $\varphi$ を与え、${\forall}\mathrm{I}$ が続きます。
:::

::: solution exr:fnd-exists-monotone
$[\forall x \, (\varphi \to \psi)]^1$ および $[\forall x \, \varphi]^2$ と仮定します。 ${\forall}\mathrm{E}$ を 2 回実行し、${\to}\mathrm{E}$ を実行すると $\psi$ が生成され、${\forall}\mathrm{I}$ を実行すると $\forall x \, \psi$ が生成されます。これは、$x$ が両方の仮定に拘束されているためです。次に${\to}\mathrm{I}^2$と${\to}\mathrm{I}^1$。 2 番目の主張では、$[\forall x \, (\varphi \to \psi)]^1$ と $[\exists x \, \varphi]^2$ を仮定し、${\exists}\mathrm{E}$ と $[\varphi]^3$ を使用します。 ${\forall}\mathrm{E}$、${\to}\mathrm{E}$、および ${\exists}\mathrm{I}$ は $\exists x \, \psi$ を与え、$x$ はその中にバインドされ、仮定 1 にバインドされます。 対抗モデル: $\{0, 1\}$ と$P = \{0, 1\}$と$Q = \{0\}$。この場合、$\exists x \, Q(x)$ は true であるため、前提が成り立ち、$P(1) \to Q(1)$ は失敗します。
:::

::: solution exr:fnd-equality-rules
1. $[\varphi[t/x]]^1$ と仮定すると、${=}\mathrm{E}$ は $\varphi[u/x]$、${\to}\mathrm{I}^1$ となります。逆に、@prop:fnd-equality-derived のパート 1 は $u = t$ を与え、${=}\mathrm{E}$ も同様に機能します。続いて${\wedge}\mathrm{I}$。
2. ${\exists}\mathrm{E}$と$[\forall y \, (y = x)]^1$。 ${\forall}\mathrm{E}$ と $u$ および $v$ の用語は $u = x$ および $v = x$ となり、@prop:fnd-equality-derived は $u = v$ となります。 $v$ および $u$ 上の ${\forall}\mathrm{I}$ は、どちらも想定内では空いていないため許可され、$\forall u \, \forall v \, (u = v)$ が与えられますが、$x$ は空いていません。 ${\exists}\mathrm{E}^1$ の後に名前を変更 (@prop:fnd-renaming、2 回) すると、$\forall x \, \forall y \, (x = y)$ になります。 ${\exists}\mathrm{E}$ 内の $x$ 上の ${\forall}\mathrm{I}$ は条件を破ります。
3. ${\forall}\mathrm{E}$ と $c$ および $e$ の用語は、$f(c) = f(e) \to c = e$ および ${\to}\mathrm{E}$ になります。
:::

::: solution exr:fnd-countermodel
1. $\mathbb{N}$ と $R(x, y)$ は $x > y$ として読み取られます。各 $y$ には $y + 1 > y$ があり、$x$ には $x > x$ はありません。
2. $\{0, 1\}$ と $P = \{0\}$ および $Q = \{1\}$。
3. $\{0, 1\}$と$P = \{0\}$。
4. $n \geq 1$ の $f(0) = 0$ および $f(n) = n - 1$ を含む $\mathbb{N}$: 各 $x$ は $f(x + 1)$ であり、$f(0) = f(1)$ は $0 \neq 1$ です。有限の宇宙では、宇宙に対する各関数は 1 対 1 であるため、カウンターモデルは無限でなければなりません。
:::

::: solution exr:fnd-inverse-unique
$[y \cdot x = e \wedge x \cdot z = e]^1$ と仮定します。 G2 と ${\forall}\mathrm{E}$ は $y \cdot e = y$ と $e \cdot z = z$ を与え、G1 は $(y \cdot x) \cdot z = y \cdot (x \cdot z)$ を与えます。マーカー $w$ を使用すると、${=}\mathrm{E}$ のステップは次のようになります。 $(y \cdot x) \cdot z = y \cdot w$ の $x \cdot z = e$ により、$(y \cdot x) \cdot z = y \cdot e$ が得られます。 $w \cdot z = y \cdot e$ の $y \cdot x = e$、これは $e \cdot z = y \cdot e$ になります。 $e \cdot z = w$ の $y \cdot e = y$、これは $e \cdot z = y$ になります。 $w = y$ の $e \cdot z = z$ は、$z = y$ になります。対称性は $y = z$ になります。次に、${\to}\mathrm{I}^1$ と ${\forall}\mathrm{I}$ を 3 回実行します。開いた仮定 G1 と G2 は文です。 G3は使用しません。
:::

::: solution exr:fnd-prenex-derive
1. 左から右へ: ${\wedge}\mathrm{E}$、${\forall}\mathrm{E}$、${\wedge}\mathrm{I}$、および ${\forall}\mathrm{I}$。仮定には空き $x$ がないため許可されます。右から左へ: ${\forall}\mathrm{E}$ と ${\wedge}\mathrm{E}$ は $\varphi$ と $\psi$ を与え、次に $\varphi$ の ${\forall}\mathrm{I}$ を与えます。 RAAはありません。
2. 左から右へ: $\exists x \, \varphi \to \psi$ では $x$ が空いていないため、$[\varphi]^1$、${\exists}\mathrm{I}$、および ${\to}\mathrm{E}$ から $\psi$、${\to}\mathrm{I}^1$、および ${\forall}\mathrm{I}$ が得られると仮定します。右から左は、一般的な形式の @exr:fnd-derive-basic のパート 4 です。 RAAはありません。
3. 左から右へは RAA が必要です。 $\psi$ には除外中間を使用します。 $\psi$、次に $\exists x \, \varphi$、そして $[\varphi]$ を含む ${\exists}\mathrm{E}$ が放電なしの ${\to}\mathrm{I}$ によって $\psi \to \varphi$ を与える場合、その後は ${\exists}\mathrm{I}$ になります。 $\neg \psi$ の場合、$[\psi]$ は $\bot$ と $\varphi$ を与えるため、空ではないユニバースを使用する $x$ という用語を含む $\psi \to \varphi$ と ${\exists}\mathrm{I}$ になります。右から左へ: ${\exists}\mathrm{E}$ と $[\psi \to \varphi]$、次に $[\psi]$、${\to}\mathrm{E}$、${\exists}\mathrm{I}$。 RAAはありません。

これらは、派生としての @lem:fol-prenex-rules の手順です。
:::

::: solution exr:fnd-compute
パート 3 は `(allI {∀x ¬P(x)} (impI 1 {¬P(x)} (impE {⊥} (hyp 0 {¬∃x P(x)}) (exI {∃x P(x)} (hyp 1 {P(x)})))))` です。他の 2 つはパッケージのテスト ファイルにあります。関数 $q$ は再帰です。$q(D)$ は、敷地内の最大の $q$ に、`allI` または `exE` のステップでの $1$ を加えたものです。値は、$1$、$2$、および $1$ です。壊れた状態の場合は、パート 3 のステップ `impI` を削除します。`(allI {∀x ⊥} (impE {⊥} (hyp 0 {¬∃x P(x)}) (exI {∃x P(x)} (hyp 1 {P(x)}))))` では、リーフ $P(x)$ が開いており、チェッカーは `nd: allI on x breaks the eigenvariable condition: x is free in the open assumption P(x)` を報告します。
:::

::: solution exr:fnd-soundness-rules
1. 音。 $\mathfrak{A} \models \forall x \, \varphi [s]$ と $a \in A$ の場合、$\mathfrak{A} \models \varphi [s(x \mid a)]$、そして項 $y$ と代入 $s(y \mid a)$ を含む @thm:fol-substitution により、$\varphi$ の自由変数の $s(x \mid a)$ と一致し、$\mathfrak{A} \models \varphi[y/x] [s(y \mid a)]$ が得られます。
2. 音。 ${\exists}\mathrm{E}$ の証明は証人 $a$ と割り当て $s(y \mid a)$ で機能し、$\exists x \, \varphi$ では $y$ が空いていないため、@thm:fol-substitution は $\varphi [s(x \mid a)]$ を $\varphi[y/x] [s(y \mid a)]$ に変換します。
3. 音が出ない: @ex:fnd-exists-faulty。
:::

::: solution exr:fnd-deduction-free
1. $\{P(x)\}^{\forall} = \{\forall x \, P(x)\}$、それ自体を派生させます。空セットはそれ自体が $\varnothing^{\forall}$ であり、$P(x) \to \forall x \, P(x)$ は $P = \{0\}$ および $s(x) = 0$ を含む $\{0, 1\}$ で失敗するため、派生はありません。
2. 文の終わりは文であるため、$(\Gamma \cup \{\sigma\})^{\forall} = \Gamma^{\forall} \cup \{\sigma\}$ および @thm:fnd-deduction が適用されます。
3. すべての代入の下で $\gamma$ を満たす構造は、その閉包を満たします。したがって、これは $\Gamma^{\forall}$ のモデルであり、@thm:fnd-soundness は各割り当ての下で $\varphi$ を与えます。
:::

::: solution exr:fnd-renaming
1. $y$ という用語を含む ${\forall}\mathrm{E}$ ($y$ は $\varphi$ には出現しないため置換可能) は $\varphi[y/x]$ を与え、$y$ 上の ${\forall}\mathrm{I}$ は $\forall y \, \varphi[y/x]$ を与えます。 $y$ は $\forall x \, \varphi$ では無料ではありません。戻る: ${\forall}\mathrm{E}$ に $x$ という用語を付けると $\varphi[y/x][x/y] = \varphi$ が得られ、$x$ では ${\forall}\mathrm{I}$ が得られます。 $\exists$、${\exists}\mathrm{E}$、$x$ ($[\varphi]$)、および ${\exists}\mathrm{I}$ (用語 $x$) の場合。前に戻ると、${\exists}\mathrm{E}$ は $y$ と $[\varphi[y/x]]$、および ${\exists}\mathrm{I}$ と $y$ という用語になります。
2. $\vdash \varphi \to \psi$ と $\forall x \, \varphi$、${\forall}\mathrm{E}$、${\to}\mathrm{E}$、${\forall}\mathrm{I}$ という仮定から、$\forall x \, \psi$ が得られます。 $\exists$ の場合は、${\exists}\mathrm{E}$ および ${\exists}\mathrm{I}$ を使用します。 $\varphi \to \psi$ の導出にはオープンな仮定がないため、失敗する条件はありません。
3. $\varphi$ の帰納法により: 接続詞の場合は命題置換を使用し、数量詞の場合は部分 1 と 2 を使用します。
:::

::: solution exr:fnd-drinker-intuitionistic
$w_0$ では、唯一の要素は $a$ であるため、$w_0$ は、$D(a) \to \forall y \, D(y)$ を強制法する場合にのみ飲酒式を強制法します。 $D(a)$ は強制法されますが、$\forall y \, D(y)$ は強制法されません。$b$ は $w_1$ のドメイン内にあり、$D(b)$ はそこに事実ではないためです。したがって、$w_0$ は式を強制法するものではなく、クリプキ モデルの健全性定理による直観的な導出はありません。二重否定は $w_0$ で強制法されます。$w_1$ より上のワールドでは $D(b)$ を強制法しないため、$w_1$ は $D(b) \to \forall y \, D(y)$ を強制法します。したがって、$w_0$ より上の各世界には、飲酒式を強制法する世界があり、その否定を強制法する世界はありません。
:::

::: solution exr:fnd-hilbert
1. 第 3 章と同様に H1 から H3。Q1 は ${\forall}\mathrm{E}$ および ${\to}\mathrm{I}$ によって作成されます。 Q2: $\forall x \, (\psi \to \varphi)$ および $\psi$ を想定します。 ${\forall}\mathrm{E}$ と ${\to}\mathrm{E}$ は $\varphi$ を与えますが、どちらの仮定でも $x$ は空きではないため、${\forall}\mathrm{I}$ は許可されます。 E1 は ${=}\mathrm{I}$、E2 は ${=}\mathrm{E}$ と $\varphi$ およびマーカー $z$ です。
2. ヒルベルト導出の帰納法により、手口の ${\to}\mathrm{E}$ と一般化の ${\forall}\mathrm{I}$ を使用します。これには、それをブロックする未解決の仮定がありません。
3. 一般化すると、$P(x)$ から $\forall x \, P(x)$ が得られます。自然演繹では、$\{0, 1\}$ および $s(x) = 0$ の $P = \{0\}$ を含む @cor:fnd-countermodel。
4. @thm:pnd-deduction のように、導出の帰納法によって。 $\varphi$ から $\forall x \, \varphi$ への一般化のステップで、帰納法仮説は $\sigma \to \varphi$ を与え、一般化は $\forall x \, (\sigma \to \varphi)$ を与え、そして $\sigma$ では $x$ が自由でないために適用される Q2 は $\sigma \to \forall x \, \varphi$ を与えます。
:::

::: solution exr:fnd-gentzen
1. $\varphi$ から $\forall x \, \varphi[x/a]$ へのバリアントのステップは、$a$ では ${\forall}\mathrm{I}$ となり、$\forall a \, \varphi$ となり、その後 @prop:fnd-renaming の名前が変更されます。 $a$も同様です。バリアントの ${\exists}\mathrm{E}$ のステップは、$\exists x \, \varphi[x/a]$ の名前を $\exists a \, \varphi$ に変更し、${\exists}\mathrm{E}$ を $a$ に変更することになります。
2. バインドされた各オカレンスの名前を、リスト $x, y, \dots$ のどこにも出現しない変数に変更し、各フリー変数の名前をリスト $a, b, \dots$ の変数に変更します。次に、量化子ルールが必要とする名前変更ステップを追加します。名前の変更は「オープンな仮定の下では自由」を保つため、私たちのルールの条件はバリアントの条件を与えます。
3. 交換導出では、式は $\exists x \, \forall y \, \varphi$、$\forall y \, \varphi$、$\varphi$、$\exists x \, \varphi$、$\forall y \, \exists x \, \varphi$ で、それぞれが仮定または結論の部分式です。酒飲み派生には $\forall y \, D(y) \vee \neg \forall y \, D(y)$ と $\neg \exists y \, \neg D(y)$ が含まれていますが、これらは $\exists x \, (D(x) \to \forall y \, D(y))$ の部分式のインスタンスではありません。
:::

::: solution exr:fnd-vandalen
すべての $t$ および $u$ を一度に $\varphi$ で誘導します。アトミックケースがルールです。 $\varphi = \neg \chi$ の場合、$t = u$ と $\neg \chi[t/x]$ から $\chi[u/x]$ を仮定し、$u = t$ による帰納法仮説 (対称性により、@prop:fnd-equality-derived と同様に ${=}\mathrm{E}_{\mathrm{at}}$ を使用) および $\bot$ によって $\chi[t/x]$ を取得します。他の接続詞も同様です。 $t$ または $u$ に含まれない $y$ を含む $\varphi = \forall y \, \chi$ の場合 (名前変更により可能)、用語 $y$ を含む ${\forall}\mathrm{E}$ は $\chi[t/x]$ を与え、帰納法仮説は $\chi[u/x]$ を与えます。次に、$y$ は $t = u$ または $\forall y \, \chi[t/x]$ で空いていないため、$y$ の ${\forall}\mathrm{I}$ が許可されます。 $\exists$ のケースは、$y$ および ${\exists}\mathrm{I}$ で ${\exists}\mathrm{E}$ を使用します。
:::
