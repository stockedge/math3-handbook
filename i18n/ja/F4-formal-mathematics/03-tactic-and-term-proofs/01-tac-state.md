---
title: 戦術の状態
---

戦術モードの証明は `by` で始まり、`by` の後に戦術のリストが続きます。Leanは 2 つの戦術の間に、証明すべきことが残っていることを記録します。インフォビューにはこのレコードが表示され、これが戦術の対象となります。

## 目標と仮説

以下は、$p$ と $q$ からの $p \wedge q$ の短い証明です。コマンド `trace_state` は状態をその場所に出力するため、メッセージおよび情報ビューで状態を読み取ることができます。

```lean
theorem F4.and_intro' (p q : Prop) (hp : p) (hq : q) : p ∧ q := by
  trace_state
  constructor
  trace_state
  · exact hp
  · exact hq
```

最初の `trace_state` は 1 つのゴールを出力し、2 つ目は 2 つのゴールを出力します。

```text
p q : Prop
hp : p
hq : q
⊢ p ∧ q
case left
p q : Prop
hp : p
hq : q
⊢ p

case right
p q : Prop
hp : p
hq : q
⊢ q
```

各目標には 2 つの部分があります。記号 `⊢` の上には仮説があり、証明で使用できる名前とそれぞれのタイプが示されています。変数 `p q : Prop` も、この意味では仮説です。仮説は型を持つ名前であり、証明は他の用語と同様の用語であるためです。記号の下はターゲット、つまり用語が必要なタイプです。ゴールには、それを作成した戦術が選択した `case left` などの名前を付けることができます。

::: definition def:tac-tactic-state (Tactic state) {lean="none: an object of the elaborator, not a declaration"}
**戦術状態**は目標のリストです。各目標には、仮説 $x_1 : A_1, \dots, x_n : A_n$ のリストであるコンテキストと、タイプ $B$ であるターゲットがあります。 $A_i$ タイプは $x_1, \dots, x_{i-1}$ を使用でき、$B$ はすべてを使用できます。目標を *閉じる* には、コンテキスト内で $B$ タイプの用語を指定することです。リストの最初の目標は *主な目標* です。
:::

戦術は主な目標に基づいて機能します。それを閉じることも、別の 1 つの目標に変更することも、複数の目標に変更することもできます。上記の戦術 `constructor` は、ゴール `p ∧ q` を `p` と `q` の 2 つのゴールに置き換え、それぞれの `exact` が 1 つのゴールを締めくくりました。リストが空の場合、インフォビューには「目標なし」と表示され、証明は完了です。 @fig:tac-state-machine はこの証明の状態を示します。

::: figure fig:tac-state-machine {fig=f4-tac-state-machine width=1.0}
`F4.and_intro'`の証明の様子。各ボックスは状態、各矢印は戦術です。 `constructor` は 1 つの目標を 2 つに変え、それぞれに同じ仮説を持ち、それぞれの `exact` で主な目標を閉じます。証明は、目標のリストが空になると終了します。
:::

## 目標は学期の穴です

戦術は目標を変えるだけではなく、用語の一部を書きます。証明の開始時点では、用語は `p ∧ q` 型の未知の 1 つであり、`?m` と書かれています。戦術 `constructor` は、コンストラクター `And.intro` をその場所に配置し、2 つの新しい未知数 `And.intro ?left ?right` を追加します。 2 つの新しい目標は、これらの未知のタイプです。次に、`exact hp` は `?left` の代わりに `hp` を置き、`exact hq` は `?right` の代わりに `hq` を置きます。

Lean はこれらの未知の変数を *メタ変数* と呼び、疑問符を付けて書き込みます。戦術状態の目標は、その型とコンテキストを備えたメタ変数です。したがって、戦術状態は、終了していない用語に残っている穴のリストです。穴がなくなったら期間は終了し、Leanはそれを証拠として保管します。コマンド `#print` はそれを示します。

```lean
#print F4.and_intro'
```

```text
theorem F4.and_intro' : ∀ (p q : Prop), p → q → p ∧ q :=
fun p q hp hq => ⟨hp, hq⟩
```

`⟨hp, hq⟩` という用語は、第 2 章のかっこ表記では `And.intro hp hq` です。ステートメント `∀ (p q : Prop), p → q → p ∧ q` は関数型であるため、引数 `p q hp hq` は `fun` の変数になりました。

::: definition def:tac-proof-term (Proof term) {lean="none: a term of Lean in a role, not a declaration"}
定理の **証明項** は、Leanが証明として保存する、メタ変数を持たない項です。その型は定理の記述です。証明がどのように書かれたとしても、証明用語はLeanがチェックするものです。
:::

::: definition def:tac-tactic-proof (Tactic proof) {lean="none: a form of Lean source, not a declaration"}
ステートメント $B$ の **戦術証明** は、`by` の後の戦術のリストです。Leanは $B$ という 1 つの目標を達成して州でそれを実行します。それぞれの戦術は状態を変更し、証明用語のいくつかの穴を埋めます。証明は状態に目標がないときに完了し、満たされた項が証明項になります。
:::

戦術証明はプログラムであり、証明項はその出力です。証明を書くために用語を見る必要はありませんが、証明に関する質問の中には、その用語の長さ、使用する補題、必要な公理など、その用語に関する質問もあります。

## いくつかの目標とフォーカス ドット

戦術が複数の目標を達成した場合、次の戦術は最初の目標に作用します。 `F4.and_intro'` の証明では、`exact hp` と `exact hq` の 2 行はドットなしでも機能します。最初の行は `case left` を閉じ、次に `case right` が主な目標です。ドットによって構造が可視化されます。 `· tac` の行は主な目標に * 焦点を当てています。つまり、ドットの後の戦術は、より深い窪みにあり、その目標のみが表示され、それを閉じる必要があります。そうでない場合、Lean はドットでエラーを返します。

ゴールが開いたままになっている証明では、`by` でエラーが発生します。ここでは、`constructor` が 2 つのゴールを決め、ゴールは 1 つだけです。

```text
example (p q : Prop) (hp : p) (hq : q) : p ∧ q := by
  constructor
  exact hp
```

```text
error: unsolved goals
case right
p q : Prop
hp : p
hq : q
⊢ q
```

エラーには、残っているゴールとその名前がリストされます。フォーカス ドットを使用すると、証明の各部分がどこで終わるのかがわかります。セクション 3.6 では長い校正刷りのレイアウトに戻ります。

::: check chk:tac-state
1. `F4.and_intro'` の証明で、`constructor` の後にどのメタ変数があり、その型は何ですか?
2. 状態には目標 `case left ⊢ p` と `case right ⊢ q` があり、次の行は `exact hq` です。何が起こるのですか？
3. `p q : Prop` が目標の仮説の中にリストされているのはなぜですか?
:::
