---
title: クラシックシークエント
---

Gentzen は [@gentzen1935] で 2 つの計算法を提供しました。LJ は直観主義的論理、LK は古典的論理です。 LK では、シークエントの右側にも複数の式があり、ルールは右側が空いている LJ のルールです。このセクションでは、[@troelstra2000] では G3cp と呼ばれる Kleene の形式で LK を提供し、その検索によって古典的な真実が決定されることを示し、これから LK のカット除去の簡単な証明を導き出します。

## 微積分LK

LK のシーケンスは $\Gamma \Rightarrow \Delta$ で、式のマルチセット $\Gamma$ および $\Delta$ を持ちます。 $\Gamma$ の式が偽であるか、$\Delta$ の式が真である場合、真理の割り当て (@def:plf-truth-assignment) の下で成立します。つまり、左側の論理積は右側の論理和を意味します。ルールは次のとおりです
$$ \Gamma, p \Rightarrow \Delta, p\ \mathrm{Ax} \qquad \Gamma, \bot \Rightarrow \Delta\ \mathrm{L}{\bot} $$
$$ \dfrac{\Gamma, A, B \Rightarrow \Delta}{\Gamma, A \wedge B \Rightarrow \Delta}\ \mathrm{L}{\wedge} \qquad \dfrac{\Gamma \Rightarrow \Delta, A \qquad \Gamma \Rightarrow \Delta, B}{\Gamma \Rightarrow \Delta, A \wedge B}\ \mathrm{R}{\wedge} $$
$$ \dfrac{\Gamma, A \Rightarrow \Delta \qquad \Gamma, B \Rightarrow \Delta}{\Gamma, A \vee B \Rightarrow \Delta}\ \mathrm{L}{\vee} \qquad \dfrac{\Gamma \Rightarrow \Delta, A, B}{\Gamma \Rightarrow \Delta, A \vee B}\ \mathrm{R}{\vee} $$
$$ \dfrac{\Gamma \Rightarrow \Delta, A \qquad \Gamma, B \Rightarrow \Delta}{\Gamma, A \to B \Rightarrow \Delta}\ \mathrm{L}{\to} \qquad \dfrac{\Gamma, A \Rightarrow \Delta, B}{\Gamma \Rightarrow \Delta, A \to B}\ \mathrm{R}{\to} $$
ここで、$p$ は原子です。両方の部分を保持する 1 つのルール $\mathrm{R}{\vee}$ があり、$\mathrm{L}{\to}$ の左側の前提は $A \to B$ を保持しません。 Gentzen の LJ は、連続する各 [@gentzen1935] の右側に式が最大 1 つある LK であり、この制限により直感的になります。その下では、$\mathrm{R}{\vee}$ は、$\mathrm{R}{\vee}_1$ と $\mathrm{R}{\vee}_2$ が行うように、1 つの部分を選択する必要があり、右側に $A$ がある $\mathrm{L}{\to}$ の左側の前提は、結論の右側の式を失います。

`seq -lk "((p → q) → p) → p"` が出力した LK のパースの法則は次のとおりです。

```text
R→   ⇒ ((p → q) → p) → p
  L→   (p → q) → p ⇒ p
    R→   ⇒ p, p → q
      Ax   p ⇒ p, q
    Ax   p ⇒ p
```

LJ が実行できないステップは 3 行目です。後続の $\Rightarrow p, p \to q$ は、$p \to q$ を証明する間、右側に $p$ を保持し、その上の公理はこの $p$ を使用します。 LJ では、$\mathrm{L}{\to}$ の左前提の右辺は $p \to q$ のみである必要があり、$p \Rightarrow q$ は導出できません。法律 $\neg\neg p \to p$ も同様です。

```text
R→   ⇒ ¬¬p → p
  L→   ¬¬p ⇒ p
    R→   ⇒ p, ¬p
      Ax   p ⇒ p, ⊥
    L⊥   ⊥ ⇒ p
```

## 検索が古典的な真実を決定する

LK のすべての規則には、LJ にはない特性があります。つまり、真理の割り当ては、何らかの前提を反駁する場合に限り、結論を反駁します。 $\mathrm{L}{\to}$ の場合、$\Gamma$ と $A \to B$ がすべて true で、$\Delta$ がすべて false の場合、$v$ での結論は失敗します。この場合、$A$ が false であるか、$B$ が true であるため、左の前提または右の前提が失敗します。他のルールも同様にチェックされます。したがって、ルールの順序は重要ではなく、検索を戻す必要はありません。

::: algorithm alg:cutel-lk (Search in LK) {lean="none: the classical calculus LK is not yet defined in Lean"}
入力: 連続した $\Gamma \Rightarrow \Delta$。出力: LK での導出、またはシーケンスを否定する真理の割り当て。

1. $\Delta$ の原子が $\Gamma$ にある場合、または $\bot$ が $\Gamma$ にある場合は、公理または $\mathrm{L}{\bot}$ を返します。
2. $\Gamma$ または $\Delta$ にアトムまたは $\bot$ ではない式がある場合は、左側からルールを適用し、各前提を検索します。前提条件が代入を与えた場合は、それを返します。それ以外の場合は、前提の導出に関するルールを返します。
3. それ以外の場合、すべての式は原子または $\bot$ であり、両側に原子はなく、左側には $\bot$ はありません。 $\Gamma$ のアトムを true にし、他のすべてを false にする代入を返します。
:::

これは関数 `ProveLK` のステップ 2 です。ここで、`step` は施設を順番に検索します。

```go file=examples/F7/seq/lk.go region=cutel-lk
for _, m := range g {
    rest := without(g, m)
    switch m.Kind {
    case cuho.And:
        return step(LAnd, m, [2][]*P{with(rest, m.A, m.B), delta})
    case cuho.Or:
        return step(LOr, m, [2][]*P{with(rest, m.A), delta}, [2][]*P{with(rest, m.B), delta})
    case cuho.Imp:
        return step(LImp, m, [2][]*P{rest, with(delta, m.A)}, [2][]*P{with(rest, m.B), delta})
    }
}
for _, m := range delta {
    rest := without(delta, m)
    switch m.Kind {
    case cuho.And:
        return step(RAnd, m, [2][]*P{g, with(rest, m.A)}, [2][]*P{g, with(rest, m.B)})
    case cuho.Or:
        return step("R∨", m, [2][]*P{g, with(rest, m.A, m.B)})
    case cuho.Imp:
        return step(RImp, m, [2][]*P{with(g, m.A), with(rest, m.B)})
    }
}
```

::: theorem thm:cutel-lk (Cut-free completeness of LK) {lean="none: the classical calculus LK and its invertible rules are not yet defined in Lean"}
後続の $\Gamma \Rightarrow \Delta$ は、すべての真理の割り当ての下で成立する場合に限り、LK で導出可能です。 @alg:cutel-lk はすべてのシーケンスで停止し、シーケンスがすべての代入に当てはまる場合は導出を返し、そうでない場合は反駁する代入を返します。
:::

::: proof
ルールの各前提には、その結論より接続詞が 1 つ少ないため、検索は停止します。結論の反駁は前提を反駁するため、各ルールは健全であり、導出可能な順序はすべての割り当ての下で成り立ちます。ステップ 3 で検索が原子のシーケンスで終了した場合、割り当てはそのシーケンスを反駁します。左側のすべてのアトムは true になり、右側のすべてのアトムは false になりますが、$\bot$ は左側にはありません。前提の反駁は結論の反駁であるため、割り当ては $\Gamma \Rightarrow \Delta$ の分岐に進みます。したがって、sequent がすべての代入で成立する場合、検索では代入が返されず、導出が返されます。
:::

テスト `TestLK` は、$2000$ ランダム数式に対して検索を実行し、真理値表のトートロジーを正確に導き出すことを確認します。 $p \to q$ では、`no derivation; refuted by p = 1, q = 0` が出力されます。

定理により、LK のカット除去が一度に得られます。 LKにカットルールを追加
$$ \dfrac{\Gamma \Rightarrow \Delta, D \qquad \Gamma, D \Rightarrow \Delta}{\Gamma \Rightarrow \Delta}\ \mathrm{Cut}. $$
それは健全です。割り当てが結論を反駁する場合、それは $D$ の値によって左の前提または右の前提を反駁します。したがって、LK + Cut でのその後の導出可能はすべての割り当ての下で保持され、@thm:cutel-lk によって LK で導出可能になります。この証明は短いですが、カットを使用して導出を変換する方法は提供されておらず、結果のサイズに制限もありません。また、完全性定理にも依存します。述語論理では、それ自体の証明が必要です。 LK [@gentzen1935] に対する Gentzen の証明には @lem:cutel-cut のケースがあり、述語ロジックにも同様に機能します。この設定では、カットを削除するコストが @prop:cutel-growth よりもはるかに高くなります。 F13「証明理論」ではこれを取り上げています。

::: check chk:cutel-lk
1. $\Rightarrow p \vee \neg p$ で @alg:cutel-lk を使用します。どのルールが使用されますか?
2. @alg:cutel-lk は $(p \to q) \to p \Rightarrow q$ に対してどの割り当てを返しますか?
3. @thm:cutel-lk の証明が LJ に対して機能しないのはなぜですか?
:::
