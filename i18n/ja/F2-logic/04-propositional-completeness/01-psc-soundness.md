---
title: 健全性
---

自然演繹の各規則は、真理値表と一致するように選択されました。このセクションでは、その発言を定理に変換し、その定理を使用して一部の式が導出できないことを証明します。

## 健全性定理

第 3 章と同様に、派生では $\neg \varphi$ は $\varphi \to \bot$ として読み取られ、$\varphi \leftrightarrow \psi$ は $(\varphi \to \psi) \wedge (\psi \to \varphi)$ として読み取られます。 $\max(1 - a, 0) = 1 - a$ 以降、これらのフォームは各割り当てで同じ値を持ちます。したがって、読み取り値は値を変更せず、結合語 $\wedge$、$\vee$、$\to$ および定数 $\bot$ のみを扱うことができます。

::: theorem thm:psc-soundness (健全性)
式の各セット $\Gamma$ と各式 $\varphi$: $\Gamma \vdash \varphi$ の場合は、$\Gamma \models \varphi$。
:::

**健全性定理** によれば、導出は真の仮定から誤った結論に至ることは決してありません。その証明には、それぞれの導出とその未解決の仮定について、より強力な主張が必要です。導出のオープンな仮定は前提から結論まで変化する可能性があり、帰納法はそれらに従う必要があります。

::: proof
結論 $\varphi$ と開いた仮定の集合 $A$ をもつ導出 $D$ について、$P(D)$ が次のように言います: $A$ のすべてのペアの式を満たす各真理値割り当て $v$ は $\varphi$ を満たす。導出 (@lem:pnd-induction-derivations) の帰納法によって、各 $D$ に対する $P(D)$ を証明します。次に、定理は次のとおりです。$D$ が $\Gamma$ から $\varphi$ を導出する場合、$A$ の公式は $\Gamma$ にあり、したがって、$\Gamma$ を満たす各 $v$ はそれらを満たし、したがって $\overline{v}(\varphi) = 1$ も満たします。

1 つのノード $\varphi$ による導出には $A = \{(\varphi, n)\}$ があり、$P$ が成立します。ここで、$D$ をルールで終了し、$D_1, \dots, D_k$ を公開仮定 $A_1, \dots, A_k$ を使用した前提の導出とし、$P$ が各 $D_i$ に対して成り立つと仮定します。 $A$ の式を満たす割り当て $v$ を修正します。ルールが何も放電しない各前提では、$A_i \subseteq A$、つまり $v$ は $A_i$ の式を満たし、前提は $v$ の下で真です。それぞれのルールを確認していきます。

1. ${\wedge}\mathrm{I}$、${\wedge}\mathrm{E}$、${\vee}\mathrm{I}$、${\to}\mathrm{E}$ は何も放電しません。彼らの前提は $v$ の下では真実であり、真理値表は次のような結論を与えます。 $\min(a, b) = 1$の場合は$a = 1$。 $a = 1$の場合は$\max(a, b) = 1$。 $a = 1$および$\max(1 - a, b) = 1$の場合は$b = 1$。
2. ${\bot}\mathrm{E}$。その前提 $\bot$ は $v$ のもとでも真になりますが、これは不可能です。したがって、$A$ の式を満たす $v$ はなく、$P(D)$ が成り立ちます。
3. ${\to}\mathrm{I}^n$、結論は$\varphi \to \psi$。 $\overline{v}(\varphi) = 0$の場合は$\overline{v}(\varphi \to \psi) = 1$。 $\overline{v}(\varphi) = 1$ の場合、$A_1 \subseteq A \cup \{(\varphi, n)\}$ であるため、$v$ は $A_1$ の式を満たします。 $P(D_1)$、$\overline{v}(\psi) = 1$、つまり $\overline{v}(\varphi \to \psi) = 1$ によって。
4. ${\vee}\mathrm{E}^{m, n}$、敷地内は $\varphi \vee \psi$、$\chi$、$\chi$。最初の前提では何も放電しないため、$\overline{v}(\varphi \vee \psi) = 1$ になります。 $\overline{v}(\varphi) = 1$と言います。すると、$v$ は $A_2 \subseteq A \cup \{(\varphi, m)\}$ の式を満たし、$P(D_2)$ は $\overline{v}(\chi) = 1$ になります。 $\overline{v}(\psi) = 1$の場合も同様に$D_3$を使用します。
5. $\mathrm{RAA}^n$、結論は$\varphi$。 $\overline{v}(\varphi) = 0$の場合、$\overline{v}(\neg \varphi) = 1$、$v$は$A_1 \subseteq A \cup \{(\neg \varphi, n)\}$の式を満たします。 $P(D_1)$、$\overline{v}(\bot) = 1$では不可能です。つまり$\overline{v}(\varphi) = 1$。

したがって、それぞれの場合に $P(D)$ が当てはまります。
:::

::: lean thm:psc-soundness
:::

${\to}\mathrm{I}$ のケースは、なぜこの主張が $\Gamma$ だけでなく未解決の仮定について語らなければならないのかを示しています。導出内部では、前提 $\psi$ は追加の前提 $\varphi$ に依存しており、$v$ の下では真である必要はありません。帰納法は、リーフからそれを放出するルールに至るまでの仮定に従います。

## 数式が導出できないことを示す

健全性は、すべての派生に関する質問を 1 つの割り当てに関する質問に変えます。 $\Gamma \nvdash \varphi$ を証明するには、派生は無限にあるため、リストすることはできません。しかし、$\Gamma$ を満たし、$\varphi$ に値 $0$ を与える割り当て $v$ が見つかった場合、$\Gamma \not\models \varphi$ となり、健全性は $\Gamma \nvdash \varphi$ になります。このような $v$ は *対抗モデル* です。

::: example ex:psc-converse (逆は導出できません)
$p$ は $p \to q$ と $q$ から派生できますか?英語で読むと、これは「雨が降ったら、通りが濡れている、通りが濡れている、だから雨が降る」というステップですが、これは無効です。割り当て $v(p) = 0$、$v(q) = 1$ は、$p \to q$ と $q$ に値 $1$ を与え、$p$ に値 $0$ を与えます。つまり、$p \to q, q \not\models p$、健全性では$p \to q, q \nvdash p$です。 @fig:psc-countermodel は表を示し、3 行目にカウンターモデルが示されています。
:::

::: figure fig:psc-countermodel {fig=f2-psc-countermodel width=0.7}
2 つの仮定 $p \to q$ および $q$ と結論 $p$ の表。両方の仮定の値が $1$ である行では、結論の結果の値が $1$ である必要があります。マークされた行 $p = 0$、$q = 1$ はこれを中断します。これは対抗モデルであり、健全性から見て、$p \to q$ および $q$ からの $p$ の派生は存在しません。
:::

同じ方法で、第 3 章のルールが無仮定から $\bot$ を導き出すことができないことを証明します。各割り当ては $\bot$ に値 $0$ を与えます。カウンターモデルは、導出が導出可能性の証明書であるのと同じように、導出不可能であることの短い証明書です。プログラムは検索によって対抗モデルを見つけます。第 2 章のツールを使用して、$\Gamma \cup \{\neg \varphi\}$ が充足可能 (@prop:plf-consequence-unsat) であるかどうかを尋ねます。

::: algorithm alg:psc-countermodel (対抗モデルを探す)
入力: 式の有限集合 $\Gamma$ と式 $\varphi$。出力: $\Gamma$ と $\overline{v}(\varphi) = 0$ を満たす代入 $v$、または $\Gamma \models \varphi$ の答え。

1. $C \gets$ $\Gamma$ および $\neg \varphi$ の各式の Tseitin 変換の節 (式ごとに異なる新しい変数)
2. $C$ で DPLL を実行します。 $C$ が満足できないと報告された場合は、「$\Gamma \models \varphi$」を返します。
3. それ以外の場合は、$\Gamma$ および $\varphi$ の変数に対する満足のいく代入の値を返します。
:::

Tseitin 変換は充足可能性 (@prop:bool-tseitin) を維持し、異なる式の節は式の変数のみを共有します。したがって、$\Gamma \cup \{\neg \varphi\}$ が満たされる場合、$C$ はまさに満たされます。パッケージ example/F2/sat は、第 2 章の関数 `Tseitin` および `DPLL` を使用してアルゴリズムを実行します。

```go file=examples/F2/sat/countermodel.go region=countermodel
var vs Vars
var c CNF
for _, g := range gamma {
    c = append(c, Tseitin(g, &vs)...)
}
c = append(c, Tseitin(formula.Neg(phi), &vs)...)
v, ok := DPLL(c, len(vs.Names), &Stats{})
if !ok {
    return nil, false // Γ ∪ {¬φ} is unsatisfiable, so Γ ⊨ φ
}
a := formula.Assignment{}
for k, name := range vs.Names {
    if name[0] != '_' { // skip the new variables of the Tseitin transformation
        a[name] = v[k+1]
    }
}
return a, true
```

パッケージのテストは、F1、第 1 章のトートロジーに対して `Countermodel` を実行します (対応モデルが見つからない場合)。また、ランダム ペア $\Gamma$、$\varphi$ に対して実行し、真理値表と一致します。 「$\Gamma \models \varphi$」を返すと、@sec:psc-completeness は派生が存在することを示します。プログラムはそれを構築しません。

## 3 つの値の表

第 3 章では、パースの法則の各導出には RAA (@prop:pnd-peirce) が使用されており、$p \vee \neg p$ には直観的な導出はないと主張しました。これらの式はトートロジーであるため、値 $0$ および $1$ の健全性はこれを示すことができません。価値観を変えていきます。 3 つの値 $0 < \tfrac{1}{2} < 1$ を取得し、それらの関数を定義します。
$$ a \wedge b = \min(a, b), \qquad a \vee b = \max(a, b), \qquad a \to b = \begin{cases} 1 & \text{if } a \leq b, \\ b & \text{if } a > b, \end{cases} \qquad \bot = 0. $$
$0$ と $1$ では、これらは第 1 章の真理値表です。$\neg a = a \to 0$ では、$\neg 0 = 1$ と $\neg \tfrac{1}{2} = \neg 1 = 0$ が得られます。 3 つの値の割り当て $w$ では、各変数に 3 つの値のいずれかが与えられ、@thm:plf-valuation-extension と同様に、これらの関数によってすべての式に拡張されます。 $\varphi$ の値を $\overline{w}(\varphi)$ と書きます。

::: proposition prop:psc-peirce-not-intuitionistic (3つの価値観と直観的ロジック)
$D$ を、結論 $\varphi$ と未解決の仮定 $A$ による直観的な導出とする。それぞれの 3 値の割り当て $w$、$\overline{w}(\varphi) \geq \min \{\overline{w}(\chi) : (\chi, n) \in A\}$ について、空のセットの最小値は $1$ です。特に、$\vdash_{\mathrm{i}} \varphi$ の場合は、$w$ ごとに $\overline{w}(\varphi) = 1$ になります。だからどれも
$$ p \vee \neg p, \qquad \neg \neg p \to p, \qquad ((p \to q) \to p) \to p $$
RAA なしでも導出可能です。
:::

::: proof
3 つの値に関する 2 つの事実が証拠をもたらします。まず、すべての $a$、$b$、$c$: $c \leq (a \to b)$ の場合に限り、$\min(c, a) \leq b$。 $a \leq b$ の場合、両側が成立します。 $a > b$ の場合、右側には $c \leq b$ と表示され、$a > b$ 以降、$c \leq b$ の場合は $\min(c, a) \leq b$ が正確に当てはまります。 2 番目は、$\min(c, \max(a, b)) = \max(\min(c, a), \min(c, b))$、任意の番号です。

$A$の計算式の最小値を$m(A)$と書きます。 @thm:psc-soundness の証明と同様に、$D$ の帰納法によって $\overline{w}(\varphi) \geq m(A)$ を証明します。 1 つのノードでの導出は明らかです。 ${\wedge}\mathrm{I}$、${\wedge}\mathrm{E}$、および ${\vee}\mathrm{I}$ の場合、クレームは $\min$ と $\max$ のプロパティに従います。 ${\to}\mathrm{E}$ の場合、$c = (a \to b)$ の最初のファクトにより $\min(a \to b, a) \leq b$ が得られます。 ${\bot}\mathrm{E}$、$m(A) \leq \overline{w}(\bot) = 0$の場合、つまり$m(A) = 0$。 ${\to}\mathrm{I}^n$ の場合、結論は $\varphi \to \psi$: $A_1 \subseteq A \cup \{(\varphi, n)\}$、したがって $\min(m(A), \overline{w}(\varphi)) \leq m(A_1) \leq \overline{w}(\psi)$、そして最初の事実は $m(A) \leq \overline{w}(\varphi \to \psi)$ を与えます。 ${\vee}\mathrm{E}$の場合は$m = m(A)$とします。次に、他の 2 つの施設のそばに $m \leq \max(\overline{w}(\varphi), \overline{w}(\psi))$、$\min(m, \overline{w}(\varphi)) \leq \overline{w}(\chi)$、$\min(m, \overline{w}(\psi)) \leq \overline{w}(\chi)$ があります。 2 番目の事実により、$m = \min(m, \max(\overline{w}(\varphi), \overline{w}(\psi))) \leq \overline{w}(\chi)$ が得られます。

ここで、$w(p) = \tfrac{1}{2}$ と $w(q) = 0$ とします。次に$\overline{w}(p \vee \neg p) = \max(\tfrac{1}{2}, 0) = \tfrac{1}{2}$と$\overline{w}(\neg \neg p \to p) = (1 \to \tfrac{1}{2}) = \tfrac{1}{2}$。パースの法則の場合、$p \to q = 0$、つまり $(p \to q) \to p = 1$ となり、式全体の値は $1 \to \tfrac{1}{2} = \tfrac{1}{2}$ になります。 3 つのどれにも $1$ という値はありません。
:::

::: lean prop:psc-peirce-not-intuitionistic
:::

ルール RAA は証明が破綻する場所であり、RAA は 3 つの式すべてを導き出すため、破綻しなければなりません。 $\neg \neg p \to p$ の導出では、RAA は $\neg \neg p$ と $\neg p$ からの $\bot$ の導出から $p$ を導出します。 $w(p) = \tfrac{1}{2}$ では、前提 $\neg p$ の値は $0$ であるため、前提のクレームには $0 \geq 0$ のみが記載されます。しかし、結論としては、$p$ には値 $1$ を持つ未解決の仮定 $\neg \neg p$ が 1 つあり、$p$ には値 $\tfrac{1}{2}$ があります。 @fig:psc-three-valued が計算を提供します。 3 つの値は小さなヘイティング代数を形成し、証明はこれら 3 つの値の代わりに各ヘイティング代数に対して機能します。クリプキ モデルは、直観的ロジックが [@vandalen2013] を導き出さないすべての式に対して同じ作業を実行します。

::: figure fig:psc-three-valued {fig=f2-psc-three-valued width=0.95}
左: $0$、$\tfrac{1}{2}$、$1$ の値に関する $a \to b$ の表。四隅のエントリは古典的なテーブルです。右: $w(p) = \tfrac{1}{2}$、$w(q) = 0$ における @prop:psc-peirce-not-intuitionistic の 3 つの式の値を内側から外側に計算したもの。各式は、$1$ ではなく、値 $\tfrac{1}{2}$ で終わります。
:::

::: check chk:psc-soundness
1. $p \vee q \nvdash p \wedge q$ を示す対抗モデルを見つけます。
2. @thm:psc-soundness の証明で、各代入で $\bot$ が false であることを使用するのはどれですか?
3. $w(p) = \tfrac{1}{2}$ の下の $\neg \neg (p \vee \neg p)$ の値を計算します。結果は第 3 章の $\vdash_{\mathrm{i}} \neg \neg (p \vee \neg p)$ と一致しますか?
:::
