---
title: プルーフチェック
---

@sec:pnd-why のプロパティ 2 は、アルゴリズムが証明をチェックできることを要求します。このセクションでは、自然演繹のアルゴリズムを示し、それが線形時間で実行されることを示します。また、同じ導出の 2 番目のレイアウトも番号付き行で提供されます。これは、多くの教科書や一部の証明アシスタントで使用される形式です。

## データとしての導出

プログラムは派生をノードのツリーとして保存します。各ノードは、そのルールの名前、そのラベル、その結論、その前提の派生のリストを保持します。仮定は、ルール `hyp` を持つノードであり、独自のラベルがあり、プレミスはありません。パッケージ example/F2/nd は、ノードごとに 1 組のかっこを含むテキスト形式で導出を読み取ります。

```text
(impI 1 {p → (q → p)} (impI 2 {q → p} (hyp 1 {p})))
```

これは、$p$ および $q$ の @ex:pnd-h1 の導出です。ルール名は、`andI`、`andE1`、`andE2`、`impI`、`impE`、`orI1`、`orI2`、`orE`、`botE`、および `raa` です。ルール `orE` は 2 つのラベルを取り、他の放電ルールは 1 つを取り、他のルールは 1 つも取りません。

## チェッカー

最初のアイデアは、@def:pnd-derivation のステップ 2 のように、開いた仮定を葉から下に計算することです。パッケージのチェッカーは逆に、ルートから上に向かって進みます。スコープ、つまりラベルから数式までのマップを保持します。ルールがラベル $n$ で $\psi$ を放電する前提に入ると、$n$ を $\psi$ に設定し、前提を離れると古い値を復元します。スコープ内にラベルが付いている仮定は、スコープの式を保持する必要があり、それは無視されます。ラベルがスコープ内にない仮定はオープンです。

::: algorithm alg:pnd-check (派生を確認する)
入力: ノードのツリー $D$。出力: 未解決の仮定のリスト、またはエラー。

1. walk$(D, s)$ と空のスコープ $s$;ウォークが収集する未解決の仮定のリストを返します
2. walk$(D, s)$: $D$ がラベル $n$ の仮定 $\varphi$ である場合:
3. $n \in s$ および $s(n) \neq \varphi$ の場合: 障害。 $n \notin s$ の場合: $(\varphi, n)$ をリストに追加します
4. それ以外の場合: $D$ の結論とその前提の結論がそのルールのインスタンスを形成しない場合: 欠陥
5. 各プレミス $D_i$: ルールがラベル $n \geq 1$ を持つ $\psi$ を放電する場合、walk$(D_i, s[n \mapsto \psi])$、そうでない場合は walk$(D_i, s)$
:::

プログラムはアルゴリズムに従います。その中で、`Norm` は 2 つの意味の結合によって $\neg \varphi$ を $\varphi \to \bot$ および $\varphi \leftrightarrow \psi$ に置き換えるので、ルールでは $\wedge$、$\vee$、$\to$、および $\bot$ のみが参照されます。関数 `under` は、スコープ内にもう 1 つのラベルを持つ前提をたどります。

```go file=examples/F2/nd/check.go region=check
var open []*formula.Formula
scope := map[int]*formula.Formula{}
var walk func(d *Derivation) error
// under walks d with the label l in scope for the formula f, and then restores the scope
under := func(d *Derivation, l int, f *formula.Formula) error {
    if l == 0 {
        return fmt.Errorf("nd: label 0 cannot be discharged")
    }
    old, had := scope[l]
    scope[l] = f
    err := walk(d)
    if had {
        scope[l] = old
    } else {
        delete(scope, l)
    }
    return err
}
walk = func(d *Derivation) error {
    c := Norm(d.Concl)
    s := make([]*formula.Formula, len(d.Sub))
    for i, p := range d.Sub {
        s[i] = Norm(p.Concl)
    }
    bad := func() error { return fmt.Errorf("nd: the rule %s does not give %s", d.Rule, d.Concl) }
    switch d.Rule {
    case "hyp":
        if f, ok := scope[d.Labels[0]]; ok {
            if !formula.Equal(f, c) {
                return fmt.Errorf("nd: the assumption %s has label %d, which discharges %s", d.Concl,
                    d.Labels[0], f)
            }
            return nil
        }
        open = append(open, d.Concl)
        return nil
    case "andI":
        if !formula.Equal(c, formula.Conj(s[0], s[1])) {
            return bad()
        }
    case "andE1", "andE2":
        if s[0].Kind != formula.And || !formula.Equal(c, part(s[0], d.Rule == "andE1")) {
            return bad()
        }
    case "impI":
        if c.Kind != formula.Imp || !formula.Equal(c.B, s[0]) {
            return bad()
        }
        return under(d.Sub[0], d.Labels[0], c.A)
    case "impE":
        if !formula.Equal(s[0], formula.Impl(s[1], c)) {
            return bad()
        }
    case "orI1", "orI2":
        if c.Kind != formula.Or || !formula.Equal(s[0], part(c, d.Rule == "orI1")) {
            return bad()
        }
    case "orE":
        if s[0].Kind != formula.Or || !formula.Equal(s[1], c) || !formula.Equal(s[2], c) {
            return bad()
        }
        if err := walk(d.Sub[0]); err != nil {
            return err
        }
        if err := under(d.Sub[1], d.Labels[0], s[0].A); err != nil {
            return err
        }
        return under(d.Sub[2], d.Labels[1], s[0].B)
    case "botE":
        if !formula.Equal(s[0], bot) {
            return bad()
        }
    case "raa":
        if !formula.Equal(s[0], bot) {
            return bad()
        }
        return under(d.Sub[0], d.Labels[0], formula.Impl(c, bot))
    }
    for _, p := range d.Sub {
        if err := walk(p); err != nil {
            return err
        }
    }
    return nil
}
err := walk(d)
```

::: proposition prop:pnd-check (チェッカーは正しく直線的です)
@alg:pnd-check は、$D$ が派生ではない場合に正確に障害を報告します。 $D$ が導出の場合、@def:pnd-open-assumption の開いた仮定を返します。各ノードを 1 回訪問し、その時間は $D$ の式の全長に比例します。
:::

::: proof
$D$ の帰納法により、$D$ が導出であり、$D$ と $n \in s$ の各開いたペア $(\chi, n)$ が $\chi = s(n)$ を持っている場合に限り、walk$(D, s)$ が障害なしで終了することを示します。その場合、ラベルが $s$ にない $D$ のオープン ペアを収集します。リーフの場合、これはステップ 3 です。ルールのあるノードの場合、ステップ 4 でインスタンスがチェックされます。ルールにより、前提 $D_i$ 内のラベル $n$ を持つ $\psi$ が放電されます。仮説によれば、$D_i$ のウォークは、$D_i$ が派生であり、ラベル $n$ の開いたペアが式 $\psi$ を持ち、他の開いたペアが $s$ と一致する場合に正確に成功します。真ん中が@def:pnd-derivationのステップ2の状態です。これは、$n$ のラベルがなく、$s$ のラベルもない、$D$ で開いたままの $D_i$ のオープン ペアを収集します。ルートに空のスコープがある場合、これがクレームです。各ノードは 1 回訪問され、ノードでの作業は式の長さが時間的に線形に比較されることになります。マップは、スコープの各ステップを平均して一定時間で与えます。
:::

@fig:pnd-checker は、H2 導出の各行のスコープを示します。導出をチェックするプログラムには、検索も真理値表も必要ありません。導出にはすべての情報が含まれており、チェッカーは各ステップを確認するだけです。これが証明アシスタントを信頼できるものにします。証明をチェックするプログラムは小さく、証明の検索はすべてプログラムの外部で行われます。

::: figure fig:pnd-checker {fig=f2-pnd-checker width=0.95}
公理 H2 の導出に関する @alg:pnd-check。結論から言うと、各 ${\to}\mathrm{I}$ は、右側の行ごとに示すように、そのラベルをスコープに追加します。色の各葉は、その行の範囲内で同じ式を使用してそのラベルを見つけます。そのため、4 枚の葉すべてが排出され、導出には未解決の仮定がありません。
:::

## ボックス付きのライン

導出は番号付きの行として記述することもできます。各行には公式と理由があります。仮定は垂直バーとして描かれたボックスを開き、その仮定を解消するルールがボックスを閉じます。つまり、ボックス全体が線の範囲として引用されます。ボックス内の行は、同じボックス内または周囲のボックス内のその上の行を使用できますが、すでに閉じられているボックス内の行は使用できません。これは F.B. Fitch のレイアウトであり、@fig:pnd-fitch はどちらの方法でも同じ導出を示します。

::: figure fig:pnd-fitch {fig=f2-pnd-fitch width=0.95}
$(p \vee q) \to (q \vee p)$ をツリーとして (左)、ボックスを含む 7 行として (右) 派生させます。 1 行目のボックスは 6 行目まで続き、7 行目の ${\to}\mathrm{I}$ でボックスを閉じます。 2 行目から 3 行目と 4 行目から 5 行目のボックスは、6 行目の ${\vee}\mathrm{E}$ の 2 つのケースです。
:::

2 つのレイアウトには同じ情報が含まれています。行をツリーに変えるには、最後の行から始めて、ボックスが排出された葉として閉じることを想定して、各行の上に引用されている行のツリーを描きます。 2 回引用された行は 2 つのコピーを与えるため、ツリーは行のリストよりも大きくなる可能性があります。ツリーを線に変えるには、各前提が結論の前に来るようにそのノードをリストし、それに依存する線の周囲に排出された仮定ごとにボックスを描画します。線は上から下に伸びるため、手書きで書きやすいです。ツリーは、各式がどの仮定に依存しているかを一目で示します。

::: check chk:pnd-checking
1. @fig:pnd-dischargeの右ツリーをテキスト形式で記述します。
2. @alg:pnd-check は `(impI 1 {p → q} (hyp 1 {q}))` に対して何を報告しますか?
3. @fig:pnd-fitch の 5 行目で 3 行目を引用してもよいでしょうか?なぜだめですか？
:::
